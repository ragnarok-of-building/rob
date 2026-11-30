package view

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"ragnarok-of-building/internal/calc"
)

// The best random options ("BAs") of one worn item: every roll of each
// position at its highest value, alone and in pairs of two positions, by a
// goal that may be the damage, the damage per second, or a number of the
// status window (after-cast delay, variable cast, ASPD...).

// The goals besides the optimizer's (GoalDamage, GoalMaxHP...).
const (
	GoalDPS   = "dps"   // damage per use × uses per second
	GoalAfter = "after" // after-cast delay removed (bDelayrate)
	GoalCast  = "cast"  // variable cast removed
	GoalASPD  = "aspd"
)

// BAGoals are the goals of the best random options, in menu order.
var BAGoals = [][2]string{
	{GoalDamage, "Dano por uso"}, {GoalDPS, "Dano por segundo"}, {GoalAfter, "Pós-conjuração"},
	{GoalCast, "Conjuração variável"}, {GoalASPD, "ASPD"}, {GoalMaxHP, "HP máx."},
	{GoalPhysDef, "Defesa física"}, {GoalMagDef, "Defesa mágica"}, {GoalCRate, "C.RATE"},
}

// needsTarget reports a goal measured against the damage window's target.
func needsTarget(goal string) bool {
	return goal == GoalDamage || goal == GoalDPS || goal == GoalPhysDef || goal == GoalMagDef
}

// pointGoal: a goal whose gain is a difference of points, not a ratio.
func pointGoal(goal string) bool {
	return goal == GoalAfter || goal == GoalCast || goal == GoalASPD || goal == GoalMaxHP || goal == GoalCRate
}

// BARoll is one random option at one position of the item.
type BARoll struct {
	Pos   int // 0-based
	ID    int
	Value int
	Label string // "ATQ +20"
}

// BAPick is one or two rolls with what they give.
type BAPick struct {
	Rolls []BARoll
	Gain  string // "+3,4%", "+4", "−5%"
	// DPS is the damage per second's change, for the goals of time
	// (pós, conjuração, ASPD); empty otherwise or without a target.
	DPS   string
	score float64
}

// BAPosition is a position's rolls, best first, that gain something.
type BAPosition struct {
	Pos     int
	Current string // the roll worn there now ("" for none)
	Picks   []BAPick
}

// BAResult is the best random options of the item in a slot.
type BAResult struct {
	Slot, Item     string
	Goal           string
	Attack, Target string
	Base           string // the goal's value now
	NoTarget       bool   // the goal needs a target and there is none
	NoRanges       bool   // the item's options or their ranges are not known
	Positions      []BAPosition
	Combos         []BAPick // the best pairs of two positions
	Tested         int
	Partial        bool // the time ran out
}

// BASlots lists the worn slots whose item has random options with known
// ranges: [slot, the slot's name, the item's name].
func (v *Views) BASlots(b calc.Build, l string) [][3]string {
	c := v.s.opt.Catalog
	var out [][3]string
	for _, info := range append(append([]slotInfo{}, equipSlots...), shadowSlots...) {
		e, ok := b.Equip[info.Key]
		if !ok {
			continue
		}
		if spec := c.ItemOpts[e.Item]; spec != nil && len(spec.Positions) > 0 && c.Items[e.Item] != nil {
			out = append(out, [3]string{info.Key, tr(l, slotLabel(info.Key)), c.Items[e.Item].Name.Get(l)})
		}
	}
	return out
}

// baTop is how many pairs the result keeps.
const baTop = 10

// BestOpts ranks the random options of the item in slot by goal. With keep,
// the item's other positions keep the options worn now; without it they
// are empty.
func (v *Views) BestOpts(ctx context.Context, b calc.Build, slot, goal string, keep bool, l string) BAResult {
	s := v.s
	c := s.opt.Catalog
	b = cloneBuild(b)
	calc.Normalize(&b, c)
	res := BAResult{Slot: slot, Goal: goal}
	e, ok := b.Equip[slot]
	it := c.Items[e.Item]
	if !ok || it == nil {
		res.NoRanges = true
		return res
	}
	res.Item = it.Name.Get(l)
	m := c.Monster(b.Target)
	if m != nil {
		res.Target = m.NameIn(l)
	}
	res.Attack = tr(l, "Ataque básico")
	if sk := c.Skills[b.Atk.Skill]; sk != nil {
		res.Attack = sk.Name.Get(l) + " " + tr(l, "Nv.") + " " + strconv.Itoa(b.Atk.Level)
	}
	if needsTarget(goal) && m == nil {
		res.NoTarget = true
		return res
	}
	spec := c.ItemOpts[e.Item]
	// The rolls each position can take, at their highest value.
	var pools [][]BARoll
	if spec != nil {
		for i, rolls := range spec.Positions {
			var pool []BARoll
			for _, r := range rolls {
				if ro := c.RandomOpts[r.ID]; ro != nil && r.Max != 0 {
					pool = append(pool, BARoll{Pos: i, ID: r.ID, Value: r.Max, Label: ro.Label(l, r.Max)})
				}
			}
			pools = append(pools, pool)
		}
	}
	if len(pools) == 0 {
		res.NoRanges = true
		return res
	}
	slots := linkedSlots(b, slot)
	// worn[i]: the roll the position holds in the base build.
	worn := make([][2]int, len(pools))
	if keep {
		for i := range worn {
			if i < len(e.Opts) {
				worn[i] = e.Opts[i]
			}
		}
	}
	for i := range pools {
		if i < len(e.Opts) {
			if ro := c.RandomOpts[e.Opts[i][0]]; ro != nil {
				res.Positions = append(res.Positions, BAPosition{Pos: i, Current: ro.Label(l, e.Opts[i][1])})
				continue
			}
		}
		res.Positions = append(res.Positions, BAPosition{Pos: i})
	}
	with := func(set map[int][2]int) calc.Build {
		opts := slices.Clone(worn)
		for i, o := range set {
			opts[i] = o
		}
		return editSlots(b, slots, func(e *calc.Equip) { e.Opts = slices.Clone(opts) })
	}
	score := func(nb calc.Build) float64 { return s.baScore(nb, goal) }
	base := score(with(nil))
	res.Base = baValue(goal, base, l)
	// clash: a roll already on another position of the item (an option
	// does not repeat on one item).
	clash := func(id int, skip ...int) bool {
		for i, o := range worn {
			if o[0] == id && !slices.Contains(skip, i) {
				return true
			}
		}
		return false
	}

	// Every roll alone, then every pair of two positions.
	type job struct{ a, b BARoll }
	var jobs []job
	for _, pool := range pools {
		for _, r := range pool {
			if !clash(r.ID, r.Pos) {
				jobs = append(jobs, job{a: r, b: BARoll{Pos: -1}})
			}
		}
	}
	for i := range pools {
		for j := i + 1; j < len(pools); j++ {
			for _, ra := range pools[i] {
				for _, rb := range pools[j] {
					if ra.ID != rb.ID && !clash(ra.ID, i, j) && !clash(rb.ID, i, j) {
						jobs = append(jobs, job{a: ra, b: rb})
					}
				}
			}
		}
	}
	scores := make([]float64, len(jobs))
	for i := range scores {
		scores[i] = math.NaN()
	}
	var mu sync.Mutex
	done := runPar(ctx, len(jobs), func(k int) {
		jb := jobs[k]
		set := map[int][2]int{jb.a.Pos: {jb.a.ID, jb.a.Value}}
		if jb.b.Pos >= 0 {
			set[jb.b.Pos] = [2]int{jb.b.ID, jb.b.Value}
		}
		sc := score(with(set))
		mu.Lock()
		scores[k] = sc
		mu.Unlock()
	})
	res.Partial = !done
	// A pair is shown only when it beats both of its rolls alone (not one
	// good roll and one that adds nothing).
	alone := map[[2]int]float64{} // position, option -> score
	for k, jb := range jobs {
		if jb.b.Pos < 0 && !math.IsNaN(scores[k]) {
			alone[[2]int{jb.a.Pos, jb.a.ID}] = scores[k]
		}
	}
	gains := func(sc, than float64) bool {
		if pointGoal(goal) {
			return sc > than+0.05
		}
		return sc > than*1.0005
	}
	seen := map[[2]int]int{} // a pair of options -> its index in Combos
	for k, jb := range jobs {
		sc := scores[k]
		if math.IsNaN(sc) {
			continue
		}
		res.Tested++
		if !gains(sc, base) {
			continue
		}
		pick := BAPick{Gain: baGain(goal, base, sc, l), score: sc}
		if jb.b.Pos < 0 {
			pick.Rolls = []BARoll{jb.a}
			p := &res.Positions[jb.a.Pos]
			p.Picks = append(p.Picks, pick)
			continue
		}
		sa, oka := alone[[2]int{jb.a.Pos, jb.a.ID}]
		sb, okb := alone[[2]int{jb.b.Pos, jb.b.ID}]
		if !oka || !okb || !gains(sc, max(sa, sb)) {
			continue
		}
		pick.Rolls = []BARoll{jb.a, jb.b}
		key := [2]int{min(jb.a.ID, jb.b.ID), max(jb.a.ID, jb.b.ID)}
		if i, ok := seen[key]; ok { // the same two options in other positions
			if sc > res.Combos[i].score {
				res.Combos[i] = pick
			}
			continue
		}
		seen[key] = len(res.Combos)
		res.Combos = append(res.Combos, pick)
	}
	byScore := func(ps []BAPick) {
		sort.SliceStable(ps, func(i, j int) bool { return ps[i].score > ps[j].score })
	}
	byScore(res.Combos)
	if len(res.Combos) > baTop {
		res.Combos = res.Combos[:baTop]
	}
	for i := range res.Positions {
		byScore(res.Positions[i].Picks)
	}
	// What the goals of time do to the damage per second.
	if (goal == GoalAfter || goal == GoalCast || goal == GoalASPD) && m != nil {
		dpsBase := s.baScore(with(nil), GoalDPS)
		fill := func(p *BAPick) {
			set := map[int][2]int{}
			for _, r := range p.Rolls {
				set[r.Pos] = [2]int{r.ID, r.Value}
			}
			if dpsBase > 0 {
				p.DPS = pctChange(s.baScore(with(set), GoalDPS)/dpsBase, l)
			}
		}
		for i := range res.Combos {
			fill(&res.Combos[i])
		}
		for i := range res.Positions {
			for j := range res.Positions[i].Picks[:min(len(res.Positions[i].Picks), 5)] {
				fill(&res.Positions[i].Picks[j])
			}
		}
	}
	return res
}

// baScore is the build's value for a goal, higher is better.
func (s *Server) baScore(b calc.Build, goal string) float64 {
	c := s.opt.Catalog
	switch goal {
	case GoalDPS:
		r := calc.Compute(b, c)
		d := s.damageView(b, r, "pt")
		return d.Dmg.Expected * d.Timing.PerSec
	case GoalAfter:
		return float64(-calc.Compute(b, c).Bonuses["bDelayrate"])
	case GoalCast:
		return 100 - calc.Compute(b, c).Cast().VarLeft
	case GoalASPD:
		return float64(calc.Compute(b, c).ASPD)
	}
	return s.optScore(b, goal)
}

// baValue is the goal's value as text.
func baValue(goal string, sc float64, l string) string {
	switch goal {
	case GoalAfter:
		if sc == 0 {
			return "0%"
		}
		return fmt.Sprintf("−%s%%", fmtFloat(sc, 0, l))
	case GoalCast:
		return fmt.Sprintf(tr(l, "%s%% restante"), fmtFloat(100-sc, 1, l))
	case GoalASPD:
		return strconv.Itoa(int(sc))
	}
	return fmtInt(int64(math.Round(goalValue(goal, sc))))
}

// baGain is the change from base to sc as text.
func baGain(goal string, base, sc float64, l string) string {
	switch goal {
	case GoalAfter, GoalCast:
		return "−" + fmtFloat(sc-base, 1, l) + "%"
	case GoalASPD, GoalMaxHP, GoalCRate:
		return "+" + fmtInt(int64(math.Round(sc-base)))
	}
	if base <= 0 {
		return ""
	}
	return pctChange(sc/base, l)
}

// fmtFloat writes f with d decimals, with a decimal comma but in English,
// and no ",0".
func fmtFloat(f float64, d int, l string) string {
	t := strconv.FormatFloat(f, 'f', d, 64)
	t = strings.TrimSuffix(t, ".0")
	if l != "en" {
		t = strings.Replace(t, ".", ",", 1)
	}
	return t
}

// ApplyBA puts the pick's rolls on the slot's item.
func (v *Views) ApplyBA(b calc.Build, slot string, p BAPick) calc.Build {
	for _, r := range p.Rolls {
		b = v.SetOpt(b, slot, r.Pos, [2]int{r.ID, r.Value})
	}
	return b
}
