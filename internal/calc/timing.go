package calc

import (
	"math"
	"strings"

	"ragnarok-of-building/internal/gamedata"
)

// Timing is how often the attack can be used: its times after the
// build's reductions, the time from one use to the next, and what sets
// that pace.
type Timing struct {
	CastMs, FixedMs int // variable and fixed cast
	// The skill's own cast times at its level, before the build's
	// reductions.
	BaseCastMs, BaseFixedMs int
	AfterMs                 int // after-cast delay
	CooldownMs              int
	MotionMs                int // the attack motion of the build's ASPD
	// NoMotionFloor: the skill is not paced by the attack motion (only its
	// own after-cast delay holds the next action back).
	NoMotionFloor bool
	CycleMs       int // from one use to the next
	// Limit sets the pace: "cast", "after", "cooldown" or "aspd".
	Limit  string
	PerSec float64 // uses per second
	SP     int     // SP per use (0 for a basic attack)
}

// latamTimings are LATAM's skill times where latam-ro-calc's 2022
// rebalance reference has them (latam_timing_gen.go). rAthena's skill_db
// carries kRO's later times (Poder Esmagador: delay 0,7 s, cooldown 0,5 s
// where LATAM and bROWiki have none and 0,3 s), so these win over it.
var latamTimings = map[string]PhaseTiming{}

func regLatamTiming(code string, t PhaseTiming) { latamTimings[code] = t }

// apply puts the times t has over cast, fixed, after and cooldown (ms).
func (t PhaseTiming) apply(lv int, cast, fixed, after, cooldown *int) {
	for _, x := range []struct {
		spec *TimeSpec
		ms   *int
	}{{t.Cast, cast}, {t.Fixed, fixed}, {t.After, after}, {t.Cooldown, cooldown}} {
		if x.spec != nil {
			*x.ms = x.spec.Ms(lv)
		}
	}
}

// motionMs is the time between basic attacks at an ASPD (renewal: 50 ÷
// (200 − ASPD) hits a second); skills wait for it too.
func motionMs(aspd int) int {
	return max(1, (200-min(aspd, 199))*20)
}

// noMotionFloor are the skills the attack motion does not pace: their own
// after-cast delay releases the next action (latam-ro-calc's
// ignoreAspdFloor: only Earth Drive, as reported to it).
var noMotionFloor = map[string]bool{"LG_EARTHDRIVE": true}

// motionFloor is the least time from one use's start to the next: the
// attack motion, or none for the skills it does not pace.
func (t Timing) motionFloor() int {
	if t.NoMotionFloor {
		return 0
	}
	return t.MotionMs
}

// AttackTiming works out the attack's pace: a basic attack every motion;
// a skill every cast + the longest of its after-cast delay and its cooldown,
// at least the motion apart (start to start). The times come from rAthena's
// skill_db (Skill.Times), LATAM's own where latam-ro-calc has them
// (latamTimings), with the build's cast, delay and cooldown bonuses.
func AttackTiming(r Result, c *gamedata.Catalog, skillID, lv int) Timing {
	t := Timing{MotionMs: motionMs(r.ASPD)}
	sk := c.Skills[skillID]
	if sk == nil || skillID == 0 {
		t.CycleMs, t.Limit = t.MotionMs, "aspd"
		t.PerSec = 1000 / float64(t.CycleMs)
		return t
	}
	cast, fixed, after, cooldown := sk.Times.At(lv)
	if lt, ok := latamTimings[sk.Code]; ok {
		lt.apply(lv, &cast, &fixed, &after, &cooldown)
	}
	// A later phase's own times, where they changed.
	if pt, ok := phaseTimings[r.Phase][sk.Code]; ok && r.Phase != "" {
		pt.apply(lv, &cast, &fixed, &after, &cooldown)
	}
	perSkill := func(name string) int {
		n := 0
		for k, v := range r.Extra {
			parts := strings.Fields(k)
			if len(parts) == 2 && parts[0] == name && strings.EqualFold(strings.Trim(parts[1], `"`), sk.Code) {
				n += v
			}
		}
		return n
	}
	t.BaseCastMs, t.BaseFixedMs = cast, fixed
	ci := r.Cast()
	t.CastMs = int(math.Round(float64(cast) * ci.VarLeft / 100))
	t.FixedMs = max(0, int(math.Round(float64(fixed)*(1+float64(ci.FixedRate)/100)))+ci.FixedMs+perSkill("bSkillFixedCast"))
	t.AfterMs = max(0, int(math.Round(float64(after)*(1+float64(r.Bonuses["bDelayrate"])/100))))
	t.CooldownMs = max(0, cooldown+perSkill("bSkillCooldown"))
	wait, limit := t.MotionMs, "aspd"
	if t.AfterMs > wait {
		wait, limit = t.AfterMs, "after"
	}
	if t.CooldownMs > wait {
		wait, limit = t.CooldownMs, "cooldown"
	}
	if t.CastMs+t.FixedMs > wait {
		limit = "cast"
	}
	t.CycleMs = max(1, t.CastMs+t.FixedMs+wait)
	t.Limit = limit
	t.PerSec = 1000 / float64(t.CycleMs)
	if len(sk.SP) > 0 {
		t.SP = sk.SP[min(max(lv, 1), len(sk.SP))-1]
	}
	return t
}
