package view

import (
	"context"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// With a cycle, the optimizer's damage is the cycle's damage per second (the
// Ciclo tab's DPS: a lap's damage over its time, so ASPD, casts and delays
// count), not a use of the chosen attack; without one it is the attack's.
func TestOptimizeCycle(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	v, _ := New(Options{Catalog: c})
	b := v.NewBuild(4302) // Mestre Celestial
	b.Stats = [6]int{120, 1, 80, 80, 120, 120}
	b.Skills = map[int]int{}
	ids := map[string]int{}
	for _, s := range calc.ChainSkills(c, 4302) {
		b.Skills[s.ID] = s.MaxLv
		ids[s.Code] = s.ID
	}
	eg, fi := ids["SKE_STAR_CANNON"], ids["SKE_ALL_IN_THE_SKY"]
	if eg == 0 || fi == 0 {
		t.Skip("catalog without the Mestre Celestial's skills")
	}
	b.Atk = calc.AttackChoice{Skill: eg, Level: b.Skills[eg]}
	b.Target = 21539 // Discarded Intermediate Rgan
	b.Cycle = []int{eg, fi, fi, 0}
	calc.Normalize(&b, c)
	s := v.s
	near := func(got, want float64) bool { return math.Abs(got-want) <= 1e-6*math.Max(1, want) }

	cv := v.Build(b, "pt").Cycle
	if cv == nil || cv.DPS <= 0 {
		t.Fatal("no cycle DPS")
	}
	if got := s.optScore(b, GoalDamage); !near(got, cv.DPS) {
		t.Errorf("score with the cycle %v, want the cycle's DPS %v", got, cv.DPS)
	}
	if dmg, dps := s.attackDamage(b, calc.Compute(b, c)); !near(dmg, cv.Damage) || !near(dps, cv.DPS) {
		t.Errorf("attackDamage %v, %v; want the lap %v and DPS %v", dmg, dps, cv.Damage, cv.DPS)
	}
	res := v.Optimize(context.Background(), b, OptOptions{Goal: GoalDamage, Cards: true}, "pt")
	if !res.Cycle || !strings.HasPrefix(res.Attack, "Ciclo: ") || res.Base != goalText(GoalDamage, cv.DPS, "pt") {
		t.Errorf("result: cycle %v, attack %q, base %q (DPS %v)", res.Cycle, res.Attack, res.Base, cv.DPS)
	}

	// A faster lap is worth more: ASPD moves the score with the same damage.
	fast := b.Clone()
	fast.Buffs = map[string]int{"incagi": 10}
	if s.optScore(fast, GoalDamage) <= s.optScore(b, GoalDamage) && v.Build(fast, "pt").Cycle.LapMs < cv.LapMs {
		t.Error("a shorter lap did not raise the score")
	}

	// A skill the build no longer has is left out of the lap.
	nb := b.Clone()
	delete(nb.Skills, fi)
	if got, want := s.optScore(nb, GoalDamage), v.Build(nb, "pt").Cycle.DPS; !near(got, want) {
		t.Errorf("score with Firmamento unlearned %v, want %v", got, want)
	}

	// No cycle (or none of its attacks left): the attack alone, per use.
	for _, cy := range [][]int{nil, {fi}} {
		nb := b.Clone()
		nb.Cycle = cy
		delete(nb.Skills, fi)
		want := s.damageView(nb, calc.Compute(nb, c), "pt").Dmg.Expected
		if got := s.optScore(nb, GoalDamage); got != want || s.cycleGoal(nb, GoalDamage) {
			t.Errorf("cycle %v: score %v, want the attack's %v", cy, got, want)
		}
	}
	// Goals other than damage do not look at the cycle.
	if s.cycleGoal(b, GoalPhysDef) || s.cycleGoal(b, GoalFixed) {
		t.Error("cycle used for a goal other than damage")
	}
}
