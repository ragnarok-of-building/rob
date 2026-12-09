package view

import (
	"testing"

	"ragnarok-of-building/internal/calc"
)

// The undo history's lines say what changed.
func TestChangeText(t *testing.T) {
	c := testCatalog()
	base := calc.Build{Job: 1, BaseLv: 3, JobLv: 10, Stats: [6]int{10, 1, 1, 1, 1, 1},
		Equip: map[string]calc.Equip{calc.Weapon: {Item: 1201, Refine: 4}}, Skills: map[int]int{5: 3}}
	edit := func(f func(b *calc.Build)) calc.Build {
		b := base.Clone()
		f(&b)
		return b
	}
	for _, tc := range []struct {
		b    calc.Build
		want string
	}{
		{edit(func(b *calc.Build) { b.Stats[0] = 11 }), "FOR 10 → 11"},
		{edit(func(b *calc.Build) { b.Stats[0], b.Stats[4] = 15, 4 }), "Atributos: FOR +5, DES +3"},
		{edit(func(b *calc.Build) { b.Equip[calc.Weapon] = calc.Equip{Item: 1201, Refine: 7} }), "Arma: refino +4 → +7"},
		{edit(func(b *calc.Build) { b.Equip[calc.Weapon] = calc.Equip{Item: 1201, Refine: 4, Cards: [4]int{4001}} }), "Arma: Carta Poring"},
		{edit(func(b *calc.Build) { delete(b.Equip, calc.Weapon) }), "Arma: removido"},
		{edit(func(b *calc.Build) { b.Skills[5] = 10 }), "Golpe Fulminante nv. 10"},
		{edit(func(b *calc.Build) { b.Skills = map[int]int{5: 1, 62: 2} }), "Habilidades (2)"},
		{edit(func(b *calc.Build) { b.Buffs = map[string]int{calc.ItemEffectKey(1201): 1} }), "Faca ligado"},
		{edit(func(b *calc.Build) { b.Job, b.BaseLv = 7, 2 }), "Classe: Cavaleiro · Base Lv. 3 → 2"},
		{edit(func(b *calc.Build) { b.Job, b.BaseLv, b.JobLv = 7, 2, 1 }), "Classe: Cavaleiro · Base Lv. 3 → 2 e mais 1"},
		{base, "Mudança no build"},
	} {
		if got := changeText(c, base, tc.b, "pt"); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
	if got := changeText(c, base, edit(func(b *calc.Build) { b.Stats[0] = 11 }), "en"); got != "STR 10 → 11" {
		t.Errorf("en: %q", got)
	}
}
