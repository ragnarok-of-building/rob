package view

import (
	"fmt"
	"maps"
	"strings"

	"ragnarok-of-building/internal/calc"
)

// ---- Server phases ----
//
// A build runs on LATAM as it is ("") or on a later phase LATAM takes from
// kRO (calc.Phases). These are what the screens show of them: the choice,
// and what a phase changes for the build's class.

// PhaseOption is one choice of the Servidor selector.
type PhaseOption struct {
	ID, Label, Short, Desc string
}

// PhaseOptions are the phases a build can be simulated on, LATAM first,
// with what each one is (PT; the screens translate them).
func PhaseOptions() []PhaseOption {
	desc := map[string]string{
		"":                "250/50 · rebalanceamento de 02/06/2022 do kRO. O padrão.",
		calc.PhaseKRO2212: "kRO 21/12/2022 · roadmap LATAM: 1º tri/2027. Nível 260/55 para as 4ª classes e o rebalanceamento seguinte. Números do kRO, ainda não medidos no LATAM.",
	}
	var out []PhaseOption
	for _, p := range calc.Phases {
		out = append(out, PhaseOption{ID: p.ID, Label: p.Label, Short: p.Short, Desc: desc[p.ID]})
	}
	return out
}

// NewBuildIn is a blank build for a class on a phase, at the phase's max
// levels.
func (v *Views) NewBuildIn(jobID int, phase string) calc.Build {
	b := v.NewBuild(jobID)
	if phase == "" || calc.PhaseByID(phase) == nil || b.Job != jobID {
		return b
	}
	b.Phase = phase
	b.BaseLv, b.JobLv = calc.LevelCaps(v.s.opt.Catalog.Jobs[jobID], phase)
	return b
}

// OnPhase is the build moved to another phase: a build at its level caps
// goes to the new phase's caps (250 -> 260, and back), any other level
// stays as it is where the new caps allow it.
func (v *Views) OnPhase(b calc.Build, phase string) calc.Build {
	c := v.s.opt.Catalog
	nb := cloneBuild(b)
	nb.Phase = phase
	j := c.Jobs[b.Job]
	mb, mj := calc.LevelCaps(j, b.Phase)
	nb2, nj := calc.LevelCaps(j, phase)
	if b.BaseLv >= mb {
		nb.BaseLv = nb2
	}
	if b.JobLv >= mj {
		nb.JobLv = nj
	}
	calc.Normalize(&nb, c)
	return nb
}

// PhaseSkill is a skill of the class a phase changes: its % and times on
// LATAM and on the phase, at the build's level of it (its max if not
// learned), with the build's stats on each side.
type PhaseSkill struct {
	ID, Level      int
	Name           string
	Learned        bool
	Latam, Phase   string // "3.300% · 3 golpes"
	TLatam, TPhase string // "recarga 0,25s"; "" without a timing change
	Up, Down       bool   // the % went up or down
}

// PhaseSkills lists the skills of the build's class (its whole skill
// tree) that phase changes, learned ones first, in tree order.
func (v *Views) PhaseSkills(b calc.Build, phase, l string) []PhaseSkill {
	s := v.s
	c := s.opt.Catalog
	if calc.PhaseByID(phase) == nil || phase == "" {
		return nil
	}
	lb, pb := v.OnPhase(b, ""), v.OnPhase(b, phase)
	lr, pr := calc.Compute(lb, c), calc.Compute(pb, c)
	var learned, other []PhaseSkill
	for _, sk := range calc.ChainSkills(c, b.Job) {
		if sk == nil || !calc.PhaseChanges(phase, sk.Code) {
			continue
		}
		lv := b.Skills[sk.ID]
		row := PhaseSkill{ID: sk.ID, Level: lv, Name: sk.Name.Get(l), Learned: lv > 0}
		if lv <= 0 {
			row.Level = max(sk.MaxLv, 1)
		}
		at := func(nb calc.Build, r calc.Result) (damageView, string) {
			nb.Atk = calc.AttackChoice{Skill: sk.ID, Level: row.Level, States: b.Atk.States}
			if nb.Skills[sk.ID] < row.Level { // the formula reads the learned level
				learned := maps.Clone(nb.Skills) // nil right after a class change
				if learned == nil {
					learned = map[int]int{}
				}
				learned[sk.ID] = row.Level
				nb.Skills = learned
			}
			d := s.damageView(nb, r, l)
			txt := FmtInt(int64(d.Ratio)) + "%"
			if d.Hits > 1 {
				txt += fmt.Sprintf(" × %d", d.Hits)
			}
			return d, txt
		}
		ld, ltxt := at(lb, lr)
		pd, ptxt := at(pb, pr)
		row.Latam, row.Phase = ltxt, ptxt
		lt, pt := ld.Ratio*max(ld.Hits, 1), pd.Ratio*max(pd.Hits, 1)
		row.Up, row.Down = pt > lt, pt < lt
		row.TLatam, row.TPhase = timingDiff(ld.Timing, pd.Timing, l)
		if ltxt == ptxt && row.TLatam == "" {
			continue // the change does not show at this level (or for this build)
		}
		if row.Learned {
			learned = append(learned, row)
		} else {
			other = append(other, row)
		}
	}
	return append(learned, other...)
}

// timingDiff are the times that differ between two timings, each side as
// "pós 0,25s · recarga 0,35s"; "", "" when none does.
func timingDiff(a, b calc.Timing, l string) (string, string) {
	var as, bs []string
	add := func(label string, x, y int) {
		if x != y {
			as = append(as, tr(l, label)+" "+msText(x))
			bs = append(bs, tr(l, label)+" "+msText(y))
		}
	}
	add("conj.", a.BaseCastMs, b.BaseCastMs)
	add("fixa", a.BaseFixedMs, b.BaseFixedMs)
	add("pós", a.AfterMs, b.AfterMs)
	add("recarga", a.CooldownMs, b.CooldownMs)
	return strings.Join(as, " · "), strings.Join(bs, " · ")
}

// msText is a time in ms as "0,35s".
func msText(ms int) string {
	s := fmt.Sprintf("%.2f", float64(ms)/1000)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return strings.Replace(s, ".", ",", 1) + "s"
}
