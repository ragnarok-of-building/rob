package view

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// The optimizer's buffs (OptOptions.Buffs): every buff the Buffs window
// offers and the build does not have on, each tried alone, at each of its
// values; the best value of each buff is suggested, in groups like the
// window's. A buff of an exclusive group (one song, one manual) replaces
// the one on.

// buffCand is one buff at one value.
type buffCand struct {
	key   string
	state bool // a class buff, kept in Atk.States; otherwise in Build.Buffs
	value int
	group string // the Buffs window's group (Portuguese)
	label string
	skill int // icon
	item  int // icon (consumables)
}

// classBuffsGroup is the group of the class's own buffs.
const classBuffsGroup = "Buffs da classe"

// buffCands lists the buffs to try on b: the party buffs, the class's own
// (Atk.States), the consumables and the EXP and drop items, at every value
// but the one on. The "Outros" numbers are left out.
func (s *Server) buffCands(b calc.Build, l string) []buffCand {
	c := s.opt.Catalog
	byCode := map[string]*gamedata.Skill{}
	for _, sk := range c.Skills {
		byCode[sk.Code] = sk
	}
	name := func(code, label string) (string, int) {
		if sk := byCode[code]; sk != nil {
			if n := sk.Name.Get(l); n != "" {
				return n, sk.ID
			}
			return tr(l, label), sk.ID
		}
		return tr(l, label), 0
	}
	var out []buffCand
	// add lists a buff's values: each choice, or on (1) without choices.
	add := func(cd buffCand, choices [][2]string, cur int) {
		if len(choices) == 0 {
			choices = [][2]string{{"1", ""}}
		}
		for _, ch := range choices {
			v, err := strconv.Atoi(ch[0])
			if err != nil || v <= 0 || v == cur {
				continue
			}
			x := cd
			x.value = v
			if ch[1] != "" && len(choices) > 1 {
				x.label += " (" + tr(l, ch[1]) + ")"
			}
			out = append(out, x)
		}
	}
	own := calc.OwnBuffSkills(c, b.Job)
	for _, d := range calc.Buffs {
		self := d.Group == calc.SelfGroup
		switch {
		case d.Group == "Outros" || d.Max > 0 && len(d.Choices) == 0:
			continue // numbers typed in
		case self && !calc.LearnsSkill(c, b.Job, d.Skill), !self && d.Skill != "" && own[d.Skill]:
			continue // not the class's, or the class's own (below)
		}
		label, sid := name(d.Skill, d.Label)
		group := d.Group
		if self {
			group = classBuffsGroup
		}
		add(buffCand{key: d.Key, group: group, label: label, skill: sid}, d.Choices, b.Buffs[d.Key])
	}
	for _, cb := range calc.ClassBuffsFor(c, b.Job) {
		if cb.AutoSkill != 0 || cb.AutoValue != 0 {
			continue // on by itself
		}
		label, sid := name(cb.Skill, cb.Label)
		choices := cb.Choices
		if cb.Toggle && len(choices) > 1 {
			choices = choices[1:2]
		}
		add(buffCand{key: cb.Key, state: true, group: classBuffsGroup, label: label, skill: sid}, choices, b.Atk.States[cb.Key])
	}
	for _, it := range calc.Consumables(c) {
		key := calc.ConsumableKey(it.ID)
		add(buffCand{key: key, group: "Consumíveis", label: it.Name.Get(l), item: it.ID}, nil, b.Buffs[key])
	}
	for _, ri := range calc.RateItems(c) {
		key := calc.ConsumableKey(ri.Item.ID)
		add(buffCand{key: key, group: "EXP e drop", label: rateLabel(ri, l), item: ri.Item.ID}, nil, b.Buffs[key])
	}
	return out
}

// withBuff is b with a buff at value v, the others of its exclusive group
// turned off.
func (s *Server) withBuff(b calc.Build, key string, state bool, v int) calc.Build {
	c := s.opt.Catalog
	b = cloneBuild(b)
	if state {
		if b.Atk.States == nil {
			b.Atk.States = map[string]int{}
		}
		excl := ""
		for _, cb := range calc.ClassBuffsFor(c, b.Job) {
			if cb.Key == key {
				excl = cb.Excl
			}
		}
		for _, cb := range calc.ClassBuffsFor(c, b.Job) {
			if excl != "" && cb.Excl == excl {
				delete(b.Atk.States, cb.Key)
			}
		}
		b.Atk.States[key] = v
	} else {
		if b.Buffs == nil {
			b.Buffs = map[string]int{}
		}
		excl := buffExcl(key)
		if excl != "" {
			for k := range b.Buffs {
				if buffExcl(k) == excl {
					delete(b.Buffs, k)
				}
			}
		}
		b.Buffs[key] = v
	}
	calc.Normalize(&b, c)
	return b
}

// buffExcl is a Build.Buffs key's exclusive group ("" = none).
func buffExcl(key string) string {
	if id, ok := strings.CutPrefix(key, calc.ConsumablePrefix); ok {
		n, _ := strconv.Atoi(id)
		if e := calc.ConsumableExcl(n); e != "" {
			return "use/" + e
		}
		return ""
	}
	for _, d := range calc.Buffs {
		if d.Key == key && d.Excl != "" {
			return "buff/" + d.Excl
		}
	}
	return ""
}

// WithBuff is b with the suggested buff on (the optimizer's Aplicar).
func (v *Views) WithBuff(b calc.Build, key string, state bool, value int) calc.Build {
	return v.s.withBuff(b, key, state, value)
}

// buffGroupsOpt measures every candidate and returns the buffs that raise
// the goal, the best value of each, in the Buffs window's groups, biggest
// gain first; and how many builds it measured.
func (s *Server) buffGroupsOpt(ctx context.Context, b calc.Build, goal string, base float64, pct func(float64) string, l string) ([]optGroup, int, bool) {
	cands := s.buffCands(b, l)
	scores := make([]float64, len(cands))
	done := runPar(ctx, len(cands), func(i int) {
		x := cands[i]
		scores[i] = s.optScore(s.withBuff(b, x.key, x.state, x.value), goal)
	})
	// The best value of each buff.
	best := map[string]int{}
	for i, x := range cands {
		if scores[i] <= base*1.0005 {
			continue
		}
		if j, ok := best[x.key]; !ok || scores[i] > scores[j] {
			best[x.key] = i
		}
	}
	var order []string // the groups as the window lists them
	byGroup := map[string][]int{}
	for i, x := range cands {
		if best[x.key] != i || scores[i] <= base*1.0005 {
			continue
		}
		if byGroup[x.group] == nil {
			order = append(order, x.group)
		}
		byGroup[x.group] = append(byGroup[x.group], i)
	}
	var out []optGroup
	for _, g := range order {
		idx := byGroup[g]
		sort.SliceStable(idx, func(a, z int) bool { return scores[idx[a]] > scores[idx[z]] })
		grp := optGroup{Kind: "buff", Slot: "buff/" + g, Label: tr(l, g)}
		for _, i := range idx {
			x := cands[i]
			o := optOption{Kind: "buff", Slot: grp.Slot, Name: x.label, Value: fmtInt(int64(scores[i] + 0.5)), Gain: pct(scores[i]),
				Positive: true, Buff: x.key, BuffValue: x.value, BuffState: x.state, SkillID: x.skill}
			if it := s.opt.Catalog.Items[x.item]; it != nil {
				o.Item = viewItem(it, l)
			}
			grp.Options = append(grp.Options, o)
		}
		out = append(out, grp)
	}
	return out, len(cands), done
}
