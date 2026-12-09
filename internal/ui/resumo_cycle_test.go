package ui

import (
	"slices"
	"testing"

	"ragnarok-of-building/internal/calc"
)

// The Ciclo tab: the list adds attacks at the end of the cycle and stays
// open; ↑ ↓ move a step, × takes it out, Limpar empties the cycle.
func TestResumoCycleTab(t *testing.T) {
	h := newHarness(t)
	a := h.a
	c := a.V.Catalog()
	ids := map[string]int{}
	a.SetBuild(a.V.NewBuild(4302)) // Mestre Celestial
	h.waitReady()
	a.Edit(func(b *calc.Build) {
		b.Stats = [6]int{120, 1, 80, 80, 120, 120}
		b.Skills = map[int]int{}
		for _, s := range calc.ChainSkills(c, 4302) {
			b.Skills[s.ID] = s.MaxLv
			ids[s.Code] = s.ID
		}
		b.Target = 21539 // Discarded Intermediate Rgan
	})
	eg, fi := ids["SKE_STAR_CANNON"], ids["SKE_ALL_IN_THE_SKY"]
	if eg == 0 || fi == 0 {
		t.Skip("catalog without the Mestre Celestial's skills")
	}
	h.waitReady()
	a.mapTab.seg[tabCiclo].Click()
	h.frame()
	if a.mapTab.tab != tabCiclo {
		t.Fatalf("tab %d after the Ciclo click", a.mapTab.tab)
	}
	cycle := func() []int { return a.Build().Cycle }
	step := func(f func()) {
		f()
		h.frame()
		h.waitReady()
		h.frame()
	}

	step(func() { a.cycle.add.Click() })
	if !a.cycle.adding {
		t.Fatal("the list of attacks did not open")
	}
	for _, id := range []int{eg, fi, 0} {
		cl := a.cycle.opts[id]
		if cl == nil {
			t.Fatalf("no option for skill %d", id)
		}
		step(func() { cl.Click() })
	}
	if got := cycle(); !slices.Equal(got, []int{eg, fi, 0}) || !a.cycle.adding {
		t.Fatalf("cycle %v (list open: %v), want [%d %d 0] with the list open", got, a.cycle.adding, eg, fi)
	}
	// The green notice names the step just added.
	if want := "Passo 3 adicionado ao ciclo: Ataque básico"; a.cycle.added != want {
		t.Errorf("notice %q, want %q", a.cycle.added, want)
	}
	step(func() { a.cycle.add.Click() }) // Voltar
	if a.cycle.adding {
		t.Fatal("Voltar left the list open")
	}
	if cv := a.View().Cycle; cv == nil || len(cv.Steps) != 3 || cv.Damage <= 0 || cv.LapMs <= 0 {
		t.Fatalf("cycle view %+v", cv)
	}

	step(func() { a.cycle.up[1].Click() })
	if got := cycle(); !slices.Equal(got, []int{fi, eg, 0}) {
		t.Errorf("after ↑ on step 2: %v", got)
	}
	step(func() { a.cycle.down[0].Click() })
	if got := cycle(); !slices.Equal(got, []int{eg, fi, 0}) {
		t.Errorf("after ↓ on step 1: %v", got)
	}
	step(func() { a.cycle.del[2].Click() })
	if got := cycle(); !slices.Equal(got, []int{eg, fi}) {
		t.Errorf("after × on step 3: %v", got)
	}
	step(func() { a.cycle.clear.Click() })
	if got := cycle(); len(got) != 0 {
		t.Errorf("after Limpar: %v", got)
	}
}
