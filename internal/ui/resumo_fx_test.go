package ui

import (
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/edit"
)

// A piece in comparison brings its item effect to the Resumo, and turning
// it on counts it in the comparison only.
func TestItemEffectsOfComparison(t *testing.T) {
	h := newHarness(t)
	a := h.a
	a.Edit(func(b *calc.Build) {
		b.Job = 4252
		if b.Equip == nil {
			b.Equip = map[string]calc.Equip{}
		}
		b.Equip[calc.Weapon] = calc.Equip{Item: 1201, Refine: 9}
	})
	h.waitReady()
	if a.itemEffects(a.View()) != nil {
		t.Fatal("item effects listed with none equipped")
	}
	a.openCompare(calc.Shoes)
	nb := a.V.Swap(a.editBuild(), calc.Shoes, 470071, -1) // Bota Desconhecida FOR: its effect from +11
	nb.Equip[calc.Shoes] = calc.Equip{Item: 470071, Refine: 11}
	a.editSet(nb)
	h.waitCompare()
	if a.itemEffects(a.View()) == nil {
		t.Fatal("the comparison's boot effect is not in the Resumo")
	}
	key := calc.ItemEffectKey(470071)
	a.SetBuild(edit.SetBuff(a.Build(), key, 1, nil)) // what its button does
	h.waitReady()
	h.waitCompare()
	cv, _ := a.compareView()
	if len(cv.Buffs.Items) == 0 || cv.Buffs.Items[0].Value != 1 {
		t.Fatalf("comparison effects %+v, want the boot's turned on", cv.Buffs.Items)
	}
	if v := a.View(); len(v.Buffs.Items) != 0 {
		t.Fatalf("build effects %+v, want none (the boot is not on)", v.Buffs.Items)
	}
}
