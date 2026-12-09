package view

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"ragnarok-of-building/internal/calc"
)

// Otimizar atributos: spends the status points by a goal, either only the
// points left over the build's stats or all of them again, and compares
// the distributions found with the build's. Raising a stat costs more the
// higher it is (calc.StatCost), so points move between stats by their
// cost, and each distribution ends spending the last points (0 left, or 1
// when no stat costs that little). The build's variable cast, ASPD and
// status immunities can be kept: a distribution that loses them never wins.

const (
	statTimeout = 20 * time.Second
	statColumns = 2 // alternatives shown between the build and the best
	// statSpare is how much of the goal a distribution may give up to
	// leave fewer points unspent (0,1%): points left are wasted.
	statSpare = 0.001
)

// StatOptions are the search's choices.
type StatOptions struct {
	Goal       string  // like BAGoals (GoalDamage when empty)
	All        bool    // redistribute every point; otherwise only those left
	KeepCast   bool    // variable cast no longer than the build's
	KeepASPD   bool    // ASPD no lower than the build's
	KeepImmune bool    // the status tolerances at 100% stay there
	Locked     [6]bool // All: the stat stays at Min (the build's when 0)
	Min        [6]int  // All: the search never goes below it
}

// StatCol is one distribution.
type StatCol struct {
	Title string
	Stats [6]int
	Left  int // points left
	Ratio float64
	Gain  StatLine
	Build calc.Build // to apply
}

// StatView is the comparison.
type StatView struct {
	NoTarget bool
	NoDamage bool
	NoPoints bool // only the points left, and none are
	TooHigh  bool // the minimums and locks spend more than the level gives
	Target   string
	Goal     string
	Budget   int // points the search spends: those left, or all
	Left     int // the build's points left
	Partial  bool
	Tested   int
	Kept     []string  // what the distributions were held to ("Conjuração variável ≤ 29%")
	Cols     []StatCol // [0] = the build; the last = the best found
	Rows     []CompareRow
}

// statSearch scores distributions of the base stats.
type statSearch struct {
	s     *Server
	ctx   context.Context
	b     calc.Build
	goal  string
	o     StatOptions
	total int // all the status points of the level
	floor [6]int
	cap   [6]int
	// What the build has, for the kept ones.
	varLeft float64
	aspd    int
	immune  []int // tolerance indexes at 100%

	mu   sync.Mutex
	seen map[[6]int]statScore
}

type statScore struct {
	score float64
	viol  float64 // how far from what is kept (0 = all kept)
}

func spentOf(st [6]int) int {
	n := 0
	for _, v := range st {
		n += calc.StatSpent(v)
	}
	return n
}

func (t *statSearch) left(st [6]int) int { return t.total - spentOf(st) }

func (t *statSearch) with(st [6]int) calc.Build {
	nb := t.b
	nb.Stats = st
	return nb
}

// goalScore is the goal's score of a computed build (see baScore).
func (s *Server) goalScore(b calc.Build, r calc.Result, goal string) float64 {
	switch goal {
	case GoalDamage, "":
		return s.damageScore(b, r)
	case GoalDPS:
		_, dps := s.attackDamage(b, r)
		return dps
	}
	if statGoal(goal) {
		return s.statScore(b, r, goal)
	}
	return s.optScore(b, goal)
}

// violation is how far r is from what the search keeps.
func (t *statSearch) violation(r calc.Result) float64 {
	v := 0.0
	if t.o.KeepCast {
		v += math.Max(0, r.Cast().VarLeft-t.varLeft-1e-9)
	}
	if t.o.KeepASPD {
		v += float64(max(0, t.aspd-r.ASPD))
	}
	if t.o.KeepImmune && len(t.immune) > 0 {
		tol := r.Tolerances()
		for _, k := range t.immune {
			v += math.Max(0, 100-tol[k].Pct)
		}
	}
	return v
}

func (t *statSearch) eval(st [6]int) statScore {
	t.mu.Lock()
	sc, ok := t.seen[st]
	t.mu.Unlock()
	if ok {
		return sc
	}
	nb := t.with(st)
	r := calc.Compute(nb, t.s.opt.Catalog)
	sc = statScore{score: t.s.goalScore(nb, r, t.goal), viol: t.violation(r)}
	t.mu.Lock()
	t.seen[st] = sc
	t.mu.Unlock()
	return sc
}

// evalAll scores the distributions in parallel.
func (t *statSearch) evalAll(list [][6]int) {
	var todo [][6]int
	t.mu.Lock()
	for _, st := range list {
		if _, ok := t.seen[st]; !ok && !slices.Contains(todo, st) {
			todo = append(todo, st)
		}
	}
	t.mu.Unlock()
	if len(todo) == 1 {
		t.eval(todo[0])
		return
	}
	ch := make(chan [6]int)
	var wg sync.WaitGroup
	for range max(1, min(len(todo), runtime.NumCPU()-1)) {
		wg.Go(func() {
			for st := range ch {
				yield()
				t.eval(st)
			}
		})
	}
	for _, st := range todo {
		if t.ctx.Err() != nil {
			break
		}
		ch <- st
	}
	close(ch)
	wg.Wait()
}

// better says a beats z: closer to what is kept, then a higher score, then
// fewer points left.
func (t *statSearch) better(a, z [6]int) bool {
	sa, sz := t.eval(a), t.eval(z)
	if math.Abs(sa.viol-sz.viol) > 1e-9 {
		return sa.viol < sz.viol
	}
	if d := sa.score - sz.score; math.Abs(d) > 1e-9*math.Max(1, math.Abs(sz.score)) {
		return d > 0
	}
	return t.left(a) < t.left(z)
}

// spends says a is as good as z with fewer points left: what is kept the
// same, and at most statSpare less of the goal.
func (t *statSearch) spends(a, z [6]int) bool {
	sa, sz := t.eval(a), t.eval(z)
	return t.left(a) < t.left(z) && math.Abs(sa.viol-sz.viol) <= 1e-9 && sa.score >= sz.score-statSpare*math.Abs(sz.score)
}

// best is the best of the distributions scored (nil list: none).
func (t *statSearch) best(list [][6]int) ([6]int, bool) {
	var out [6]int
	found := false
	for _, st := range list {
		if _, ok := t.seen[st]; !ok {
			continue
		}
		if !found || t.better(st, out) {
			out, found = st, true
		}
	}
	return out, found
}

// raise is st with stat i raised by up to n levels the points allow.
func (t *statSearch) raise(st [6]int, i, n int) [6]int {
	left := t.left(st)
	for ; n > 0 && st[i] < t.cap[i]; n-- {
		c := calc.StatCost(st[i])
		if c > left {
			break
		}
		left -= c
		st[i]++
	}
	return st
}

func (t *statSearch) free(i int) bool { return t.floor[i] < t.cap[i] }

// fill spends the points left of st step by step, each time on the stat
// that pays the most per point (or brings the kept ones back first);
// steps of 10 levels while the points last, then finer.
func (t *statSearch) fill(st [6]int) [6]int {
	for t.ctx.Err() == nil {
		left := t.left(st)
		var next [][6]int
		for _, step := range []int{10, 3, 1} {
			for i := range 6 {
				if !t.free(i) {
					continue
				}
				if x := t.raise(st, i, step); x != st && !slices.Contains(next, x) {
					next = append(next, x)
				}
			}
			if len(next) >= 3 || step == 1 {
				break
			}
		}
		if len(next) == 0 {
			return st
		}
		t.evalAll(append(next, st))
		cur := t.eval(st)
		pick, bestRate := next[0], math.Inf(-1)
		for _, x := range next {
			sx, cost := t.eval(x), float64(left-t.left(x))
			var rate float64
			if cur.viol > 1e-9 {
				rate = (cur.viol - sx.viol) / cost * 1e9 // bringing back what is kept comes first
			} else if sx.viol > 1e-9 {
				continue
			}
			rate += (sx.score - cur.score) / math.Max(1e-9, math.Abs(cur.score)) / cost
			// Equal gains (a stat that adds nothing): the cheapest levels.
			rate -= float64(x[0]+x[1]+x[2]+x[3]+x[4]+x[5]) * 1e-15
			if rate > bestRate {
				pick, bestRate = x, rate
			}
		}
		if math.IsInf(bestRate, -1) {
			return st // every raise loses something kept
		}
		st = pick
	}
	return st
}

// climb moves points from one stat to another while it pays: down by 10, 3
// or 1 levels, and the other up as far as the points go.
func (t *statSearch) climb(st [6]int) [6]int {
	for t.ctx.Err() == nil {
		var next [][6]int
		for i := range 6 {
			if !t.free(i) {
				continue
			}
			for _, d := range []int{10, 3, 1} {
				if st[i]-d < t.floor[i] {
					continue
				}
				down := st
				down[i] -= d
				for j := range 6 {
					if j == i || !t.free(j) {
						continue
					}
					if x := t.raise(down, j, 1000); !slices.Contains(next, x) {
						next = append(next, x)
					}
				}
			}
		}
		for j := range 6 {
			if x := t.raise(st, j, 1000); x != st && t.free(j) && !slices.Contains(next, x) {
				next = append(next, x)
			}
		}
		t.evalAll(next)
		x, ok := t.best(next)
		if !ok || !t.better(x, st) {
			return st
		}
		st = t.fill(x)
	}
	return st
}

// finish spends the last points (see spend): the best way, or st when they
// all lose more than statSpare.
func (t *statSearch) finish(st [6]int) [6]int {
	if x, ok := t.spend(st); ok && (t.better(x, st) || t.spends(x, st)) {
		return x
	}
	return st
}

// spend is the best of the ways of raising the stats a few levels, or
// lowering one or two to raise others, that leave the fewest points.
func (t *statSearch) spend(st [6]int) ([6]int, bool) {
	left := t.left(st)
	if left <= 0 || t.ctx.Err() != nil {
		return st, false
	}
	type combo struct {
		k    [6]int
		down int // levels lowered
	}
	// Points one or two levels lowered can free: raises may go that far
	// over what is left.
	freeable := 0
	for i := range 6 {
		if t.free(i) && st[i]-2 >= t.floor[i] {
			freeable += calc.StatSpent(st[i]) - calc.StatSpent(st[i]-2)
		} else if t.free(i) && st[i]-1 >= t.floor[i] {
			freeable += calc.StatSpent(st[i]) - calc.StatSpent(st[i]-1)
		}
	}
	reach := map[int][]combo{0: {{}}} // points spent -> ways
	for i := range 6 {
		if !t.free(i) {
			continue
		}
		type opt struct{ k, cost int }
		var opts []opt
		for k := -2; k <= 15; k++ {
			v := st[i] + k
			if k == 0 || v < t.floor[i] || v > t.cap[i] {
				continue
			}
			c := calc.StatSpent(v) - calc.StatSpent(st[i])
			if c > left+freeable {
				break
			}
			opts = append(opts, opt{k, c})
		}
		next := map[int][]combo{}
		for spent, ways := range reach {
			next[spent] = append(next[spent], ways...)
			for _, o := range opts {
				s := spent + o.cost
				if s > left+freeable {
					continue
				}
				for _, w := range ways {
					w.k[i] = o.k
					if o.k < 0 {
						w.down -= o.k
					}
					next[s] = append(next[s], w)
				}
			}
		}
		for s, ways := range next { // the fewest levels lowered first
			sort.SliceStable(ways, func(a, z int) bool { return ways[a].down < ways[z].down })
			next[s] = ways[:min(len(ways), 6)]
		}
		reach = next
	}
	most := 0
	for s := range reach {
		if s <= left {
			most = max(most, s)
		}
	}
	if most == 0 {
		return st, false
	}
	var list [][6]int
	for _, w := range reach[most] {
		x := st
		for i := range 6 {
			x[i] += w.k[i]
		}
		list = append(list, x)
	}
	t.evalAll(list)
	return t.best(list)
}

// statGains names a distribution by the stats it raises most over the
// build's ("FOR + SOR").
func statGains(cur, st [6]int, l string) string {
	idx := []int{0, 1, 2, 3, 4, 5}
	gain := func(i int) int { return calc.StatSpent(st[i]) - calc.StatSpent(cur[i]) }
	sort.SliceStable(idx, func(a, z int) bool { return gain(idx[a]) > gain(idx[z]) })
	var names []string
	for _, i := range idx[:2] {
		if gain(i) > 0 {
			names = append(names, tr(l, statNames[i]))
		}
	}
	if len(names) == 0 {
		return tr(l, "Como está")
	}
	return strings.Join(names, " + ")
}

// OptimizeStats compares the build's stats with the best distributions
// found for the goal.
func (v *Views) OptimizeStats(ctx context.Context, b calc.Build, o StatOptions, l string) StatView {
	s := v.s
	c := s.opt.Catalog
	b = cloneBuild(b)
	calc.Normalize(&b, c)
	if o.Goal == "" {
		o.Goal = GoalDamage
	}
	out := StatView{Goal: o.Goal}
	m := c.Monster(b.Target)
	if m == nil && needsTarget(o.Goal) {
		out.NoTarget = true
		return out
	}
	if m != nil {
		out.Target = m.NameIn(l)
	}
	r := calc.Compute(b, c)
	out.Left = r.Points
	t := &statSearch{s: s, b: b, goal: o.Goal, o: o, total: r.Points + spentOf(b.Stats), seen: map[[6]int]statScore{}}
	ci := r.Cast()
	t.varLeft, t.aspd = ci.VarLeft, r.ASPD
	for k, tol := range r.Tolerances() {
		if tol.Pct >= 100 {
			t.immune = append(t.immune, k)
		}
	}
	for i := range 6 {
		t.cap[i] = max(r.MaxStat, b.Stats[i])
		switch {
		case !o.All:
			t.floor[i] = b.Stats[i]
		case o.Locked[i]:
			v := b.Stats[i]
			if o.Min[i] > 0 {
				v = min(max(1, o.Min[i]), t.cap[i])
			}
			t.floor[i], t.cap[i] = v, v
		default:
			t.floor[i] = min(max(1, o.Min[i]), t.cap[i])
		}
	}
	// In "only the points left" nothing goes down: the kept ones hold.
	if o.All {
		if o.KeepCast {
			out.Kept = append(out.Kept, fmt.Sprintf(tr(l, "Conjuração variável −%s%% ou mais"), fmtFloat(100-ci.VarLeft, 1, l)))
		}
		if o.KeepASPD {
			out.Kept = append(out.Kept, fmt.Sprintf(tr(l, "ASPD %d ou mais"), r.ASPD))
		}
		if o.KeepImmune && len(t.immune) > 0 {
			var names []string
			tols := r.Tolerances()
			for _, k := range t.immune {
				names = append(names, tr(l, tols[k].Label))
			}
			out.Kept = append(out.Kept, tr(l, "Imunidade a")+" "+strings.Join(names, ", "))
		}
	} else {
		t.o.KeepCast, t.o.KeepASPD, t.o.KeepImmune = false, false, false
	}
	if o.All {
		out.Budget = t.total
	} else {
		out.Budget = max(0, r.Points)
	}
	if !o.All && r.Points <= 0 {
		out.NoPoints = true
		return out
	}
	if t.left(t.floor) < 0 {
		out.TooHigh = true
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, statTimeout)
	defer cancel()
	t.ctx = ctx
	base := t.eval(b.Stats)
	if base.score <= 0 && needsTarget(o.Goal) {
		out.NoDamage = true
		return out
	}

	// Starting points: the stats filled by the best gain per point, and
	// each stat raised first as far as it goes; with every point again,
	// also the build's own stats with what is left.
	var seeds [][6]int
	add := func(st [6]int) {
		if !slices.Contains(seeds, st) {
			seeds = append(seeds, st)
		}
	}
	add(t.fill(t.floor))
	for i := range 6 {
		if t.free(i) && ctx.Err() == nil {
			add(t.fill(t.raise(t.floor, i, 1000)))
		}
	}
	if o.All && t.left(b.Stats) >= 0 && ctx.Err() == nil {
		ok := true
		for i := range 6 {
			ok = ok && b.Stats[i] >= t.floor[i] && b.Stats[i] <= t.cap[i]
		}
		if ok {
			add(t.fill(b.Stats))
		}
	}
	// The three best go on climbing; every one ends spending the last points.
	sort.SliceStable(seeds, func(a, z int) bool { return t.better(seeds[a], seeds[z]) })
	var finals [][6]int
	for k, st := range seeds {
		if k < 3 {
			st = t.climb(st)
		}
		if x := t.finish(st); !slices.Contains(finals, x) {
			finals = append(finals, x)
		}
	}
	sort.SliceStable(finals, func(a, z int) bool { return t.better(finals[a], finals[z]) })
	// The best that leaves the fewest points, within statSpare of the best.
	for k := 1; k < len(finals); k++ {
		if t.spends(finals[k], finals[0]) {
			finals[0], finals[k] = finals[k], finals[0]
		}
	}

	col := func(title string, st [6]int) StatCol {
		sc := t.eval(st)
		cl := StatCol{Title: title, Stats: st, Left: t.left(st), Build: t.with(st)}
		if base.score != 0 {
			cl.Ratio = sc.score / base.score
		}
		cl.Gain = StatLine{Diff: baGain(o.Goal, base.score, sc.score, l), Better: sc.score > base.score*1.0005, Same: math.Abs(sc.score-base.score) <= math.Abs(base.score)*0.0005}
		if pointGoal(o.Goal) {
			cl.Gain.Better, cl.Gain.Same = sc.score > base.score+1e-9, math.Abs(sc.score-base.score) <= 1e-9
		}
		if cl.Gain.Same {
			cl.Gain.Diff = "="
		}
		return cl
	}
	out.Cols = append(out.Cols, col(tr(l, "Atual"), b.Stats))
	if len(finals) > 0 && t.eval(finals[0]).viol <= 1e-9 {
		best := finals[0]
		titles := map[string]bool{statGains(b.Stats, best, l): true}
		// Points left on the best because spending them costs more than
		// statSpare: the way that spends them is a column of its own,
		// beside the best.
		var zero *StatCol
		if t.left(best) > 1 {
			if x, ok := t.spend(best); ok && t.left(x) < t.left(best) && t.eval(x).viol <= 1e-9 {
				zc := col(tr(l, "Sem sobrar pontos"), x)
				zero = &zc
			}
		}
		alts := statColumns
		if zero != nil {
			alts--
		}
		for _, x := range finals[1:] {
			if len(out.Cols) > alts || t.eval(x).viol > 1e-9 || x == b.Stats {
				continue
			}
			title := statGains(b.Stats, x, l)
			if titles[title] {
				continue
			}
			titles[title] = true
			out.Cols = append(out.Cols, col(title, x))
		}
		if zero != nil {
			out.Cols = append(out.Cols, *zero)
		}
		out.Cols = append(out.Cols, col(tr(l, "Melhor encontrado"), best))
	}
	out.Partial, out.Tested = ctx.Err() != nil, len(t.seen)
	out.Rows = s.statRows(out.Cols, o.Goal, l)
	return out
}

// ApplyStats puts a column's stats on the build.
func (v *Views) ApplyStats(b calc.Build, st [6]int) calc.Build {
	nb := cloneBuild(b)
	nb.Stats = st
	calc.Normalize(&nb, v.s.opt.Catalog)
	return nb
}

// statRows compares the columns: the goal, the damage, and every derived
// value and tolerance that changes.
func (s *Server) statRows(cols []StatCol, goal, l string) []CompareRow {
	c := s.opt.Catalog
	if len(cols) == 0 {
		return nil
	}
	type colData struct {
		r   calc.Result
		dmg float64
		dps float64
	}
	data := make([]colData, len(cols))
	for i, cl := range cols {
		r := calc.Compute(cl.Build, c)
		data[i].r = r
		if c.Monster(cl.Build.Target) != nil {
			data[i].dmg, data[i].dps = s.attackDamage(cl.Build, r)
		}
	}
	// row: higher is better unless lower; pct shows the change in %.
	row := func(label string, main, pct, lower bool, get func(d colData) float64, show func(x float64) string) (CompareRow, bool) {
		out := CompareRow{Label: tr(l, label), Main: main}
		x0, differs := get(data[0]), false
		for i := range cols {
			x := get(data[i])
			out.Values = append(out.Values, show(x))
			d, better := "", 0
			if i > 0 && math.Abs(x-x0) > 1e-9 {
				differs = true
				up := x > x0
				if up != lower {
					better = 1
				} else {
					better = -1
				}
				if pct && x0 > 0 {
					d = pctChange(x/x0, l)
				} else {
					d = show(x - x0)
					if x > x0 && !strings.HasPrefix(d, "−") {
						d = "+" + d
					}
				}
			}
			out.Diffs, out.Better = append(out.Diffs, d), append(out.Better, better)
		}
		return out, differs
	}
	num := func(x float64) string { return fmtInt(int64(math.Round(x))) }
	dec := func(x float64) string { return fmtFloat(x, 1, l) }
	pctv := func(x float64) string { return fmtFloat(x, 0, l) + "%" }
	var out []CompareRow
	addRow := func(r CompareRow, differs bool) {
		if differs {
			out = append(out, r)
		}
	}
	if data[0].dmg > 0 {
		if s.cycleGoal(cols[0].Build, GoalDamage) {
			// With a cycle the damage goal is the cycle's damage per second.
			addRow(row("Dano por volta do ciclo", false, true, false, func(d colData) float64 { return d.dmg }, num))
			addRow(row("Dano por segundo do ciclo", goal == GoalDamage || goal == GoalDPS, true, false, func(d colData) float64 { return d.dps }, num))
		} else {
			addRow(row("Dano por uso", goal == GoalDamage, true, false, func(d colData) float64 { return d.dmg }, num))
			addRow(row("Dano por segundo", goal == GoalDPS, true, false, func(d colData) float64 { return d.dps }, num))
		}
	}
	switch goal {
	case GoalDamage, GoalDPS:
	default:
		r, _ := row(goalLabelPT(goal), true, !pointGoal(goal), false, func(d colData) float64 {
			return goalValue(goal, s.goalScore(cols[0].Build, d.r, goal))
		}, num)
		// Measured on each column's own build.
		r.Values, r.Diffs, r.Better = nil, nil, nil
		x0 := goalValue(goal, s.goalScore(cols[0].Build, data[0].r, goal))
		for i, cl := range cols {
			x := goalValue(goal, s.goalScore(cl.Build, data[i].r, goal))
			r.Values = append(r.Values, baValue(goal, x, l))
			d, better := "", 0
			if i > 0 && math.Abs(x-x0) > 1e-9 {
				d = baGain(goal, x0, x, l)
				better = 1
				if x < x0 {
					better = -1
				}
			}
			r.Diffs, r.Better = append(r.Diffs, d), append(r.Better, better)
		}
		out = append([]CompareRow{r}, out...)
	}
	stats := []struct {
		label string
		kind  string // "phys", "magic": only for that damage (damageKind)
		lower bool
		get   func(r calc.Result) float64
		show  func(float64) string
	}{
		{"ATQ", "phys", false, func(r calc.Result) float64 { return float64(r.StatusATK + r.EquipATK) }, num},
		{"ATQM", "magic", false, func(r calc.Result) float64 { return float64(r.MATKMax + r.EquipMATK) }, num},
		{"Precisão", "phys", false, func(r calc.Result) float64 { return float64(r.HIT) }, num},
		{"Crítico", "phys", false, func(r calc.Result) float64 { return r.CRIT }, dec},
		{"ASPD", "", false, func(r calc.Result) float64 { return float64(r.ASPD) }, num},
		// As the status window: the variable cast taken off ("−84,2%").
		{"Conj. var.", "", false, func(r calc.Result) float64 { return 100 - r.Cast().VarLeft }, func(x float64) string { return "−" + fmtFloat(x, 1, l) + "%" }},
		{"Esquiva", "", false, func(r calc.Result) float64 { return float64(r.FLEE) }, num},
		{"DEF", "", false, func(r calc.Result) float64 { return float64(r.SoftDEF) }, num},
		{"DEFM", "", false, func(r calc.Result) float64 { return float64(r.SoftMDEF) }, num},
		{"HP", "", false, func(r calc.Result) float64 { return float64(r.HP) }, num},
		{"SP", "", false, func(r calc.Result) float64 { return float64(r.SP) }, num},
	}
	kind := s.damageKind(cols[0].Build)
	for _, st := range stats {
		if kind.shows(st.kind) {
			addRow(row(st.label, false, false, st.lower, func(d colData) float64 { return st.get(d.r) }, st.show))
		}
	}
	tols := data[0].r.Tolerances()
	for k := range tols {
		addRow(row(tols[k].Label, false, false, false, func(d colData) float64 { return d.r.Tolerances()[k].Pct }, pctv))
	}
	addRow(row("Críticos", false, false, false, func(d colData) float64 { return float64(d.r.CritShield()) }, pctv))
	return out
}

// goalLabelPT is a goal's name (Portuguese, translated by the caller's tr).
func goalLabelPT(goal string) string {
	for _, g := range BAGoals {
		if g[0] == goal {
			return g[1]
		}
	}
	return goal
}
