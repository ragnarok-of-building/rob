package view

import (
	"math"
	"strings"

	"ragnarok-of-building/internal/calc"
)

// The Resumo's Ciclo tab: the build's skill cycle (calc.Build.Cycle), the
// attacks used in a fixed order over and over, with the damage of a lap,
// how long a lap takes and the damage per second that gives.

// CycleView is the cycle against the target.
type CycleView struct {
	Steps []CycleStep
	// Damage: the expected damage of a lap; LapMs how long a lap takes once
	// the cycle has been running; DPS the two together.
	Damage float64
	LapMs  float64
	DPS    float64
	SP     int // per lap
	// MainDPS is the main skill used alone (the Alvo tab's DPS), to set
	// the cycle against.
	MainDPS float64
	// KillMs and KillUses: when the target dies, the cycle started fresh
	// (0 when it does not within cycleKillUses uses).
	KillMs, KillUses int
	// IdleMs is the lap's waiting for cooldowns; IdleStep the step that
	// waits the longest (-1 when none waits).
	IdleMs   int
	IdleStep int
	// Options are the attacks a step can be: every learned damaging skill
	// and the basic attack, the most damage first.
	Options []CycleOption
}

// CycleStep is one step of the cycle.
type CycleStep struct {
	Skill, Level int // Skill 0 = basic attack
	Name         string
	Expected     float64 // damage per use, autocasts included
	// Missing: the build no longer has this attack (not learned, or no
	// damage); the step is left out of the lap.
	Missing bool
	calc.CycleStepTime
	// What the step's delay is made of: the after-cast delay and the
	// attack motion (DelayMs is the longest of the two).
	AfterMs, MotionMs int
	SP                int
}

// CycleOption is an attack a step can be.
type CycleOption struct {
	Skill, Level int
	Name         string
	Expected     float64
	CooldownMs   int
}

// cycleKillUses is how many uses the cycle gets to kill the target.
const cycleKillUses = 10000

// cycleView times b's cycle against the target with the damage of each
// attack the damage table (d.Table) gives; nil without a target.
func (s *Server) cycleView(b calc.Build, r calc.Result, d damageView, l string) *CycleView {
	c := s.opt.Catalog
	if d.Target == nil {
		return nil
	}
	cv := &CycleView{IdleStep: -1, MainDPS: d.Dmg.Expected * d.Timing.PerSec}
	rows := map[int]skillRow{}
	for _, row := range d.Table {
		rows[row.ID] = row
		cv.Options = append(cv.Options, CycleOption{Skill: row.ID, Level: row.Level, Name: row.Name, Expected: row.Expected,
			CooldownMs: calc.AttackTiming(r, c, row.ID, row.Level).CooldownMs})
	}
	var ts []calc.Timing
	var keys, idx []int
	var dmg []float64
	for _, id := range b.Cycle {
		st := CycleStep{Skill: id, Name: tr(l, "Ataque básico")}
		if sk := c.Skills[id]; sk != nil {
			st.Name = sk.Name.Get(l)
		}
		row, ok := rows[id]
		if !ok {
			st.Missing = true
			cv.Steps = append(cv.Steps, st)
			continue
		}
		t := calc.AttackTiming(r, c, id, row.Level)
		st.Level, st.Expected = row.Level, row.Expected
		st.AfterMs, st.MotionMs, st.SP = t.AfterMs, t.MotionMs, t.SP
		idx = append(idx, len(cv.Steps))
		cv.Steps = append(cv.Steps, st)
		ts, keys, dmg = append(ts, t), append(keys, id), append(dmg, row.Expected)
	}
	if len(ts) == 0 {
		return cv
	}
	times, lap := calc.CycleClock(ts, keys)
	for i, t := range times {
		st := &cv.Steps[idx[i]]
		st.CycleStepTime = t
		cv.Damage += st.Expected
		cv.SP += st.SP
		cv.IdleMs += t.WaitMs
		if t.WaitMs > 0 && (cv.IdleStep < 0 || t.WaitMs > cv.Steps[cv.IdleStep].WaitMs) {
			cv.IdleStep = idx[i]
		}
	}
	cv.LapMs = lap
	if lap > 0 {
		cv.DPS = cv.Damage * 1000 / lap
	}
	rounded := make([]float64, len(dmg))
	for i, x := range dmg {
		rounded[i] = math.Round(x)
	}
	cv.KillMs, cv.KillUses = calc.CycleKill(ts, keys, rounded, d.Target.HP, cycleKillUses)
	return cv
}

// cycleDamage is the optimizer's damage objective when b has a cycle: the
// expected damage of a lap, each attack computed as the damage table
// computes it (at its learned level, the chosen one with its own settings).
// Attacks the build no longer has are left out, as the Ciclo tab does; ok is
// false when b has no cycle or none of its attacks does damage. The build
// must already be normalized.
func (s *Server) cycleDamage(b calc.Build) (dmg float64, ok bool) {
	c := s.opt.Catalog
	if len(b.Cycle) == 0 || c.Monster(b.Target) == nil {
		return 0, false
	}
	r := calc.Compute(b, c)
	per := map[int]float64{}
	for _, id := range b.Cycle {
		e, seen := per[id]
		if !seen {
			e = -1
			if s.tableAttack(b, id) {
				nb := b
				nb.Atk = calc.AttackChoice{Skill: id, Level: b.Skills[id], Element: b.Atk.Element, States: b.Atk.States}
				if id == b.Atk.Skill {
					nb.Atk = b.Atk
				}
				if d := s.damageView(nb, r, "pt"); d.Dmg.Avg > 0 || id == 0 {
					e = d.Dmg.Expected
				}
			}
			per[id] = e
		}
		if e >= 0 {
			dmg, ok = dmg+e, true
		}
	}
	return dmg, ok
}

// tableAttack: id is an attack the damage table may list for b (the basic
// attack, or a learned skill with a formula or a % in its description).
func (s *Server) tableAttack(b calc.Build, id int) bool {
	if id == 0 {
		return true
	}
	c := s.opt.Catalog
	sk, lv := c.Skills[id], b.Skills[id]
	if sk == nil || lv <= 0 || sk.Free() {
		return false
	}
	_, ok := sk.RatioAt(lv)
	return ok || calc.FormulaFor(c, b.Phase, b.Job, sk.Code) != nil
}

// cycleName is b's cycle as text ("Ciclo: A → B → A"), "" without one.
func (s *Server) cycleName(b calc.Build, l string) string {
	if len(b.Cycle) == 0 {
		return ""
	}
	names := make([]string, len(b.Cycle))
	for i, id := range b.Cycle {
		names[i] = tr(l, "Ataque básico")
		if sk := s.opt.Catalog.Skills[id]; sk != nil {
			names[i] = sk.Name.Get(l)
		}
	}
	return tr(l, "Ciclo") + ": " + strings.Join(names, " → ")
}
