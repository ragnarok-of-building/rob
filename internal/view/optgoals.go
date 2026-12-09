package view

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"ragnarok-of-building/internal/calc"
)

// Goals that are a number of the status window (or of the attack's
// timing): the optimizer, Melhor item/carta and the trait search raise them
// like the damage, but they need no target and their gains read as that
// number ("+3.200", "−0,5 s").

const (
	GoalFixed   = "fixed"   // fixed cast of the attack's skill left (to close it)
	GoalCrit    = "crit"    // CRIT (chance)
	GoalCritDmg = "critdmg" // critical damage % (bCritAtkRate)
	GoalExp     = "exp"     // EXP % (calc.Rates: gear, manuals, VIP), against the target if any
	GoalDrop    = "drop"    // drop %, the same
)

// crateBase is added to C.RATE when it is scored: it is small, and 0 in many
// builds, and the rankings compare scores by their ratio.
const crateBase = 1000

type statGoalDef struct {
	// raw is the number, higher is better (a time left is negative).
	raw func(s *Server, b calc.Build, r calc.Result) float64
	// offset is added to raw to make the score: it keeps the score above 0
	// and makes the rankings' 0,05% threshold smaller than one step.
	offset float64
	// step is the least change Steps lists (0 = 0,3% of the value).
	step float64
	// text writes raw, gain a change of raw.
	text, gain func(v float64, l string) string
}

func plusInt(d float64, l string) string {
	if d = math.Round(d); d < 0 {
		return fmtInt(int64(d))
	}
	return "+" + fmtInt(int64(d))
}

func intText(v float64, l string) string { return fmtInt(int64(math.Round(v))) }

// signedNum writes d with its sign and dec decimals, then unit.
func signedNum(d float64, dec int, unit, l string) string {
	sign := "+"
	if d < 0 {
		sign, d = "−", -d
	}
	return sign + fmtFloat(d, dec, l) + unit
}

// statGoals are the status-window goals. GoalCast, GoalAfter and GoalASPD
// keep raw as the best random options read them (bestopts.go).
var statGoals = map[string]statGoalDef{
	GoalMaxHP: {raw: func(_ *Server, _ calc.Build, r calc.Result) float64 { return float64(r.HP) },
		text: intText, gain: plusInt},
	GoalCRate: {raw: func(_ *Server, _ calc.Build, r calc.Result) float64 { return float64(r.CRATE) },
		offset: crateBase, step: 1, text: intText, gain: plusInt},
	GoalASPD: {raw: func(_ *Server, _ calc.Build, r calc.Result) float64 { return float64(r.ASPD) },
		step: 1, text: intText, gain: plusInt},
	GoalCrit: {raw: func(_ *Server, _ calc.Build, r calc.Result) float64 { return float64(r.CritTenths) / 10 },
		offset: crateBase, step: 0.5,
		text: func(v float64, l string) string { return fmtFloat(v, 1, l) },
		gain: func(d float64, l string) string { return signedNum(d, 1, "", l) }},
	GoalCritDmg: {raw: func(_ *Server, _ calc.Build, r calc.Result) float64 { return float64(r.Bonuses["bCritAtkRate"]) },
		offset: crateBase, step: 1,
		text: func(v float64, l string) string { return signedNum(v, 0, "%", l) },
		gain: func(d float64, l string) string { return signedNum(d, 0, "%", l) }},
	GoalExp: {raw: func(s *Server, b calc.Build, r calc.Result) float64 {
		exp, _ := calc.Rates(r, s.opt.Catalog.Monster(b.Target))
		return float64(exp)
	}, offset: crateBase, step: 1,
		text: func(v float64, l string) string { return signedNum(v, 0, "%", l) },
		gain: func(d float64, l string) string { return signedNum(d, 0, "%", l) }},
	GoalDrop: {raw: func(s *Server, b calc.Build, r calc.Result) float64 {
		_, drop := calc.Rates(r, s.opt.Catalog.Monster(b.Target))
		return float64(drop)
	}, offset: crateBase, step: 1,
		text: func(v float64, l string) string { return signedNum(v, 0, "%", l) },
		gain: func(d float64, l string) string { return signedNum(d, 0, "%", l) }},
	// Variable cast: raw is the share removed; the text is what is left.
	GoalCast: {raw: func(_ *Server, _ calc.Build, r calc.Result) float64 { return 100 - r.Cast().VarLeft },
		offset: 100, step: 0.5,
		text: func(v float64, l string) string { return fmt.Sprintf(tr(l, "%s%% restante"), fmtFloat(100-v, 1, l)) },
		gain: func(d float64, l string) string { return signedNum(-d, 1, "%", l) }},
	// After-cast delay: raw is the share removed.
	GoalAfter: {raw: func(_ *Server, _ calc.Build, r calc.Result) float64 { return float64(-r.Bonuses["bDelayrate"]) },
		offset: 100, step: 1,
		text: func(v float64, l string) string {
			if v == 0 {
				return "0%"
			}
			return signedNum(-v, 0, "%", l)
		},
		gain: func(d float64, l string) string { return signedNum(-d, 1, "%", l) }},
	// Fixed cast of the attack's skill: raw is minus the milliseconds left,
	// so it stops rising once the cast is closed (0).
	GoalFixed: {raw: func(s *Server, b calc.Build, r calc.Result) float64 {
		return -float64(calc.AttackTiming(r, s.opt.Catalog, b.Atk.Skill, b.Atk.Level).FixedMs)
	}, offset: 20000, step: 50,
		text: func(v float64, l string) string { return secs(-v, l) + " s" },
		gain: func(d float64, l string) string {
			if d < 0 {
				return "+" + secs(-d, l) + " s"
			}
			return "−" + secs(d, l) + " s"
		}},
}

// secs writes ms as seconds with up to two decimals ("1", "0,35").
func secs(ms float64, l string) string {
	t := strings.TrimRight(strings.TrimRight(strconv.FormatFloat(ms/1000, 'f', 2, 64), "0"), ".")
	if l != "en" {
		t = strings.Replace(t, ".", ",", 1)
	}
	return t
}

// statGoal reports a goal that is a number of the status window: it needs no
// target, and gains read as that number.
func statGoal(goal string) bool {
	_, ok := statGoals[goal]
	return ok
}

// statScore is a status-window goal's score of a computed build.
func (s *Server) statScore(b calc.Build, r calc.Result, goal string) float64 {
	d := statGoals[goal]
	return d.offset + d.raw(s, b, r)
}

// goalValue is the number a score stands for.
func goalValue(goal string, score float64) float64 {
	return score - statGoals[goal].offset
}

// goalText writes a score as its number ("12.345", "0,5 s").
func goalText(goal string, score float64, l string) string {
	if d, ok := statGoals[goal]; ok {
		return d.text(score-d.offset, l)
	}
	return fmtInt(int64(score + 0.5))
}

// goalGain is a change in the score as text: "+12,5%", or the number itself
// for the status window's ("+3.200", "−0,3 s").
func goalGain(goal string, base, score float64, l string) string {
	d, ok := statGoals[goal]
	if !ok {
		if base <= 0 {
			return ""
		}
		return pctChange(score/base, l)
	}
	return d.gain(score-base, l)
}

// noFixedCast: GoalFixed has nothing to close, the attack being a basic
// attack or a skill without fixed cast.
func (s *Server) noFixedCast(b calc.Build) bool {
	sk := s.opt.Catalog.Skills[b.Atk.Skill]
	if sk == nil || b.Atk.Skill == 0 {
		return true
	}
	_, fixed, _, _ := sk.Times.At(b.Atk.Level)
	return fixed <= 0
}
