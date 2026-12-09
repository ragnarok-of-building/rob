package view

import (
	"context"
	"os"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// TestOptBuffs: with only Buffs ticked, the optimizer suggests buffs that
// raise the goal, each applied (WithBuff) giving the gain it says; by EXP,
// the VIP and the manuals; a buff on is not suggested again.
func TestOptBuffs(t *testing.T) {
	const path = "../../data/gen/catalog.json.gz"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no generated catalog")
	}
	c, err := gamedata.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(Options{Catalog: c})
	if err != nil {
		t.Fatal(err)
	}
	job, skill := 0, 0
	for id, j := range c.Jobs {
		if j.Code == "JT_ARCH_MAGE" {
			job = id
		}
	}
	for id, sk := range c.Skills {
		if sk.Code == "AG_CRYSTAL_IMPACT" {
			skill = id
		}
	}
	b := calc.Build{Job: job, BaseLv: 260, JobLv: 60, Stats: [6]int{1, 100, 100, 130, 120, 1}, Target: 21067,
		Skills: map[int]int{skill: 5}, Atk: calc.AttackChoice{Skill: skill, Level: 5}}
	calc.Normalize(&b, c)
	res := v.Optimize(context.Background(), b, OptOptions{Goal: GoalDamage, Buffs: true}, "pt")
	if res.NoItems || res.Partial {
		t.Fatalf("no items %v, partial %v", res.NoItems, res.Partial)
	}
	base := v.s.optScore(b, GoalDamage)
	n := 0
	for _, g := range res.Groups {
		if g.Kind != "buff" {
			t.Errorf("group %s of kind %s with only buffs", g.Label, g.Kind)
			continue
		}
		for i, o := range g.Options {
			n++
			if i == 0 {
				t.Logf("%s: %s %s (%d more)", g.Label, o.Name, o.Gain, len(g.Options)-1)
			}
			got := v.s.optScore(v.WithBuff(b, o.Buff, o.BuffState, o.BuffValue), GoalDamage)
			if want := goalGain(GoalDamage, base, got, "pt"); want != o.Gain || got <= base {
				t.Errorf("%s: applied gives %s, listed %s", o.Name, want, o.Gain)
			}
		}
	}
	if n == 0 {
		t.Fatal("no buff suggested for damage")
	}

	// By EXP: the 30-day VIP among them; on, it is not suggested again.
	vip := calc.ConsumableKey(23207)
	find := func(b calc.Build) bool {
		res := v.Optimize(context.Background(), b, OptOptions{Goal: GoalExp, Buffs: true}, "pt")
		for _, g := range res.Groups {
			for _, o := range g.Options {
				if o.Buff == vip {
					return true
				}
			}
		}
		return false
	}
	if !find(b) {
		t.Error("the VIP is not suggested by EXP")
	}
	if find(v.WithBuff(b, vip, false, 1)) {
		t.Error("the VIP on is suggested again")
	}
}

// TestWithBuffExcl: a buff of an exclusive group replaces the one on.
func TestWithBuffExcl(t *testing.T) {
	const path = "../../data/gen/catalog.json.gz"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no generated catalog")
	}
	c, err := gamedata.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(Options{Catalog: c})
	if err != nil {
		t.Fatal(err)
	}
	b := calc.Build{Job: 1, BaseLv: 99, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1}, Buffs: map[string]int{"moonlit": 15}}
	calc.Normalize(&b, c)
	nb := v.WithBuff(b, "swingdance", false, 5)
	if nb.Buffs["swingdance"] != 5 || nb.Buffs["moonlit"] != 0 {
		t.Errorf("buffs %v, want Ritmo Contagiante instead of Serenata ao Luar", nb.Buffs)
	}
	if b.Buffs["moonlit"] != 15 {
		t.Error("WithBuff changed the build it was given")
	}
}
