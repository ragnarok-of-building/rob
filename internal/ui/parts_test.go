package ui

import (
	"slices"
	"testing"

	"ragnarok-of-building/internal/calc"
)

// The hits of a step in the Ciclo tab: a change counts for the skill and
// leaves the other kind of hit alone; a pick without any hit is not taken.
func TestCyclePartHits(t *testing.T) {
	h := newHarness(t)
	a := h.a
	a.SetBuild(a.V.NewBuild(4307)) // Hiperaprendiz
	h.waitReady()
	const rain = 5455
	a.Edit(func(b *calc.Build) {
		b.Skills = map[int]int{}
		for _, s := range calc.ChainSkills(a.V.Catalog(), 4307) {
			b.Skills[s.ID] = s.MaxLv
		}
		b.Target, b.Cycle = 21539, []int{rain}
	})
	h.waitReady()
	a.mapTab.seg[tabCiclo].Click()
	h.frame()
	h.frame()
	parts := func() []calc.PartHits { return a.View().Cycle.Steps[0].Parts }
	if len(parts()) != 2 || len(a.cycle.parts) == 0 || len(a.cycle.parts[0]) != 2 {
		t.Fatalf("parts %v, boxes %d", parts(), len(a.cycle.parts))
	}
	before := a.View().Cycle.Damage
	set := func(i, n int) {
		a.setLanded(rain, parts(), i, n)
		h.frame()
		h.waitReady()
		h.frame()
	}
	set(0, 6)
	if got := a.Build().Landed[rain]; !slices.Equal(got, []int{6, 6}) || a.View().Cycle.Damage <= before {
		t.Errorf("landed %v, damage %v -> %v", got, before, a.View().Cycle.Damage)
	}
	set(0, 0)
	set(1, 0)
	if got := a.Build().Landed[rain]; !slices.Equal(got, []int{0, 6}) {
		t.Errorf("landed %v, want the last pick refused", got)
	}
}
