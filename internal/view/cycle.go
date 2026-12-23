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
	// Lap: whether every lap takes the same time (else LapMs is the mean
	// of laps that alternate, an estimate).
	Lap calc.CycleLap
	SP  int // per lap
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
	// Parts: the kinds of hit of the skill, with how many count.
	Parts []calc.PartHits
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
		st.Level, st.Expected, st.Parts = row.Level, row.Expected, row.Parts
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
	cv.LapMs, cv.Lap = lap.Ms, lap
	if lap.Ms > 0 {
		cv.DPS = cv.Damage * 1000 / lap.Ms
	}
	rounded := make([]float64, len(dmg))
	for i, x := range dmg {
		rounded[i] = math.Round(x)
	}
	cv.KillMs, cv.KillUses = calc.CycleKill(ts, keys, rounded, d.Target.HP, cycleKillUses)
	return cv
}

// cycleDamage is the damage of a lap of b's cycle against its target, each
// attack computed as the damage table computes it (at its learned level, the
// chosen one with its own settings), and how long the lap takes. Attacks the
// build no longer has are left out, as the Ciclo tab does; ok is false when
// b has no cycle or none of its attacks does damage. r is b computed.
func (s *Server) cycleDamage(b calc.Build, r calc.Result) (dmg, lapMs float64, ok bool) {
	c := s.opt.Catalog
	if len(b.Cycle) == 0 || c.Monster(b.Target) == nil {
		return 0, 0, false
	}
	type attack struct {
		e float64
		t calc.Timing
	}
	per := map[int]*attack{}
	var ts []calc.Timing
	var keys []int
	for _, id := range b.Cycle {
		at, seen := per[id]
		if !seen {
			if s.tableAttack(b, id) {
				nb := b
				nb.Atk = calc.AttackChoice{Skill: id, Level: b.Skills[id], Element: b.Atk.Element, States: b.Atk.States}
				if id == b.Atk.Skill {
					nb.Atk = b.Atk
				}
				if d := s.damageView(nb, r, "pt"); d.Dmg.Avg > 0 || id == 0 {
					at = &attack{e: d.Dmg.Expected, t: calc.AttackTiming(r, c, id, nb.Atk.Level)}
				}
			}
			per[id] = at
		}
		if at != nil {
			dmg, ok = dmg+at.e, true
			ts, keys = append(ts, at.t), append(keys, id)
		}
	}
	if ok {
		_, lap := calc.CycleClock(ts, keys)
		lapMs = lap.Ms
	}
	return dmg, lapMs, ok
}

// attackDamage is what every damage comparison measures for b against its
// target: with a cycle, a lap of it (its damage, and the damage per second
// of the cycle running); without, a use of the damage window's attack. r is
// b computed.
func (s *Server) attackDamage(b calc.Build, r calc.Result) (expected, dps float64) {
	if dmg, lap, ok := s.cycleDamage(b, r); ok {
		if lap > 0 {
			dps = dmg * 1000 / lap
		}
		return dmg, dps
	}
	d := s.damageView(b, r, "pt")
	return d.Dmg.Expected, d.Dmg.Expected * d.Timing.PerSec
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

// damageScore is the damage goal's measure of b: with a cycle, the damage
// per second of the cycle running, so what makes a lap faster (ASPD, cast
// times, after-cast delay, cooldowns) counts as much as what makes it hit
// harder; without, the expected damage of a use of the attack.
func (s *Server) damageScore(b calc.Build, r calc.Result) float64 {
	if dmg, lap, ok := s.cycleDamage(b, r); ok {
		if lap > 0 {
			return dmg * 1000 / lap
		}
		return dmg
	}
	return s.damageView(b, r, "pt").Dmg.Expected
}
