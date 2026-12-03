package calc

import (
	"math"
	"path/filepath"
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// TestAttackTiming: a basic attack goes 50 ÷ (200 − ASPD) times a second;
// a skill every cast + the longest of its delay, cooldown and the ASPD's
// wait (Laser Triplo Nv 5: rAthena 1 s + 0,5 s fixed cast, 0,25 s delay;
// the LATAM cooldown 0,25 s, bROWiki, against rAthena's 0,35 s).
func TestAttackTiming(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	b := Build{Job: 4253, BaseLv: 200, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1}, Skills: map[int]int{6003: 5}}
	Normalize(&b, c)
	r := Compute(b, c)

	basic := AttackTiming(r, c, 0, 0)
	if want := 50 / float64(200-r.ASPD); math.Abs(basic.PerSec-want) > 0.01 || basic.Limit != "aspd" {
		t.Errorf("basic attack: %.3f/s (%s), want %.3f/s at ASPD %d", basic.PerSec, basic.Limit, want, r.ASPD)
	}

	// LATAM's times (latam-ro-calc's 2022 reference, as bROWiki): Laser
	// Triplo has no delay and a 0,25 s cooldown (rAthena: 0,25 s and 0,35 s).
	tl := AttackTiming(r, c, 6003, 5)
	if tl.CooldownMs != 250 || tl.AfterMs != 0 || tl.SP != 60 {
		t.Errorf("Laser Triplo: cooldown %d, delay %d, SP %d; want 250, 0, 60", tl.CooldownMs, tl.AfterMs, tl.SP)
	}
	// Poder Esmagador: rAthena's delay 0,7 s and cooldown 0,5 s are kRO's
	// later ones; LATAM and bROWiki: no delay, 0,3 s.
	b.Skills = map[int]int{6004: 10}
	if ms := AttackTiming(Compute(b, c), c, 6004, 10); ms.AfterMs != 0 || ms.CooldownMs != 300 {
		t.Errorf("Poder Esmagador: delay %d, cooldown %d; want 0, 300", ms.AfterMs, ms.CooldownMs)
	}
	wait := max(tl.AfterMs, tl.CooldownMs, tl.MotionMs)
	if tl.CycleMs != tl.CastMs+tl.FixedMs+wait {
		t.Errorf("cycle %d, want cast %d + fixed %d + %d", tl.CycleMs, tl.CastMs, tl.FixedMs, wait)
	}
	if tl.FixedMs != 500 || tl.Limit != "cast" { // nothing cuts the cast at 1 DEX
		t.Errorf("fixed cast %d, limit %s; want 500, cast", tl.FixedMs, tl.Limit)
	}
	if tl.BaseFixedMs != 500 || tl.BaseCastMs != 1000 {
		t.Errorf("base times %d fixed, %d variable; want 500, 1000", tl.BaseFixedMs, tl.BaseCastMs)
	}
	// Gear taking 0,5 s of fixed cast leaves none; the skill's own stays.
	r2 := r
	r2.Bonuses = map[string]int{"bFixedCast": -500}
	for k, v := range r.Bonuses {
		if k != "bFixedCast" {
			r2.Bonuses[k] = v
		}
	}
	if t2 := AttackTiming(r2, c, 6003, 5); t2.FixedMs != 0 || t2.BaseFixedMs != 500 {
		t.Errorf("with -0,5 s fixed: %d left of %d; want 0 of 500", t2.FixedMs, t2.BaseFixedMs)
	}
}
