package calc

import (
	"path/filepath"
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// The next phase swaps only the skills it changes; the rest stay LATAM's.
func TestPhaseFormulas(t *testing.T) {
	c := &gamedata.Catalog{Jobs: map[int]*gamedata.Job{
		4255: {ID: 4255, Code: "JT_ARCH_MAGE", Parent: -1},
		4257: {ID: 4257, Code: "JT_ABYSS_CHASER", Parent: -1},
		4252: {ID: 4252, Code: "JT_DRAGON_KNIGHT", Parent: -1},
	}}
	in := func(lv int) FormulaInput {
		return FormulaInput{Lv: lv, BaseLv: 100, Catalog: c, States: map[string]int{}, Learned: map[int]int{}}
	}
	cases := []struct {
		job       int
		code      string
		lv        int
		latam, kr float64
	}{
		{4255, "AG_CRIMSON_ARROW", 5, 1500, 1750},    // 300/Nv -> 350/Nv
		{4257, "ABC_ABYSS_DAGGER", 5, 2600, 4600},    // 100 + 500/Nv -> 900/Nv
		{4252, "DK_SERVANTWEAPON", 5, 2500, 2500},    // unchanged: LATAM's
		{4255, "AG_ASTRAL_STRIKE", 10, 18300, 18300}, // unchanged
	}
	for _, k := range cases {
		latam := FormulaFor(c, "", k.job, k.code)
		next := FormulaFor(c, PhaseKRO2212, k.job, k.code)
		if latam == nil || next == nil {
			t.Fatalf("%s: no formula", k.code)
		}
		if got := latam.Ratio(in(k.lv)); got != k.latam {
			t.Errorf("%s LATAM: %.0f%%, want %.0f%%", k.code, got, k.latam)
		}
		if got := next.Ratio(in(k.lv)); got != k.kr {
			t.Errorf("%s next phase: %.0f%%, want %.0f%%", k.code, got, k.kr)
		}
		if changed := k.latam != k.kr; changed != (next.Phase == PhaseKRO2212) {
			t.Errorf("%s: phase formula %v, want %v", k.code, next.Phase != "", changed)
		}
	}
	// The hand-ported ones too.
	c.Jobs[4258] = &gamedata.Job{ID: 4258, Code: "JT_IMPERIAL_GUARD", Parent: -1}
	if f := FormulaFor(c, PhaseKRO2212, 4258, "IG_SHIELD_SHOOTING"); f == nil || f.Phase == "" || f.Ratio(in(5)) != 14900 {
		t.Errorf("Shield Shooting next phase: %v", f)
	}
}

// Levels: the fourth classes go to 260/55 on the next phase, others keep
// their caps; an unknown phase is LATAM. Times change where the phase
// changes them (Laser Triplo: delay 0,25 s, cooldown 0,35 s).
func TestPhaseBuild(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	mk := func(job int, phase string) Build {
		b := Build{Job: job, BaseLv: 275, JobLv: 70, Stats: [6]int{1, 1, 1, 1, 1, 1}, Skills: map[int]int{6003: 5}, Phase: phase}
		Normalize(&b, c)
		return b
	}
	if b := mk(4253, ""); b.BaseLv != 250 || b.JobLv != 50 {
		t.Errorf("LATAM Meister: %d/%d, want 250/50", b.BaseLv, b.JobLv)
	}
	b := mk(4253, PhaseKRO2212)
	if b.BaseLv != 260 || b.JobLv != 55 || b.Phase != PhaseKRO2212 {
		t.Errorf("next phase Meister: %d/%d (%q), want 260/55", b.BaseLv, b.JobLv, b.Phase)
	}
	r := Compute(b, c)
	if r.MaxBaseLv != 260 || r.MaxJobLv != 55 || r.Phase != PhaseKRO2212 {
		t.Errorf("next phase caps: %d/%d", r.MaxBaseLv, r.MaxJobLv)
	}
	if r250 := Compute(mk(4253, ""), c); r.TraitPoints <= r250.TraitPoints {
		t.Errorf("trait points at 260: %d, at 250: %d", r.TraitPoints, r250.TraitPoints)
	}
	if b := mk(4055, PhaseKRO2212); b.BaseLv != 200 { // a third class
		t.Errorf("third class on the next phase: base %d", b.BaseLv)
	}
	if b := mk(4253, "nope"); b.Phase != "" || b.BaseLv != 250 {
		t.Errorf("unknown phase: %q, base %d", b.Phase, b.BaseLv)
	}

	latam := AttackTiming(Compute(mk(4253, ""), c), c, 6003, 5)
	next := AttackTiming(r, c, 6003, 5)
	if latam.CooldownMs != 250 || next.CooldownMs != 350 || next.AfterMs != 250 {
		t.Errorf("Laser Triplo: LATAM cooldown %d; next phase cooldown %d, delay %d", latam.CooldownMs, next.CooldownMs, next.AfterMs)
	}
	if next.BaseCastMs != latam.BaseCastMs || next.BaseFixedMs != latam.BaseFixedMs {
		t.Errorf("Laser Triplo casts changed: %d/%d -> %d/%d", latam.BaseCastMs, latam.BaseFixedMs, next.BaseCastMs, next.BaseFixedMs)
	}
}
