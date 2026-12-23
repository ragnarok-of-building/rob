package view

import (
	"math"
	"testing"

	"ragnarok-of-building/internal/calc"
)

// TestAutocastOnSkill: with Colar Consagrado: Destino and Cajado Vivatus
// Fides +10, Talismã da Fênix casts Talismã do Jabuti nv.4 every use, and
// the expected damage per use counts it; below +10 it does not.
func TestAutocastOnSkill(t *testing.T) {
	c, v := stressCatalog(t)
	const phoenix, tortoise = 5428, 5429
	b := calc.Build{Job: 4303, BaseLv: 250, JobLv: 50, Stats: [6]int{1, 100, 100, 130, 100, 1}, Target: 1002,
		Skills: map[int]int{phoenix: 5, tortoise: 1},
		Equip: map[string]calc.Equip{calc.Weapon: {Item: 550064, Refine: 12, Grade: 2}, calc.AccLeft: {Item: 491119}}}
	calc.Normalize(&b, c)
	b.Atk.Skill, b.Atk.Level = phoenix, 5

	d := v.Build(b, "pt").D
	if len(d.Autocasts) != 1 || d.Autocasts[0].Lv != 4 || d.Autocasts[0].Rate != 1 {
		t.Fatalf("autocasts %+v, want Talismã do Jabuti nv.4 every use", d.Autocasts)
	}
	// The Jabuti nv.4 alone, as the autocast's damage.
	x := b.Clone()
	x.Skills[tortoise] = 4
	x.Atk.Skill, x.Atk.Level = tortoise, 4
	alone := v.Build(x, "pt").D.Dmg.Expected
	if got := d.Autocasts[0].Expected; math.Abs(got/alone-1) > 1e-9 {
		t.Errorf("autocast %.0f, Jabuti nv.4 alone %.0f", got, alone)
	}
	y := b.Clone()
	y.Equip[calc.Weapon] = calc.Equip{Item: 550064, Refine: 9, Grade: 2}
	if dy := v.Build(y, "pt").D; len(dy.Autocasts) != 0 {
		t.Errorf("Cajado +9 still casts: %+v", dy.Autocasts)
	}
	t.Logf("Fênix nv.5 %.0f per use, of which Jabuti nv.4 %.0f", d.Dmg.Expected, d.Autocasts[0].Expected)
}

// TestAutocastOnBasicAttack: a melee Mandraque's basic attack with
// Invocação do Abismo, Desejo das Sombras, the Apoio Sinistro shadow set
// (Onda Psíquica nv.3, 7% on LATAM) and a loyal Diabolik, as in the replay
// of 23/12/2026.
func TestAutocastOnBasicAttack(t *testing.T) {
	c, v := stressCatalog(t)
	b := calc.Build{Job: 4260, BaseLv: 244, JobLv: 50, Stats: [6]int{62, 100, 120, 120, 100, 80}, Traits: [6]int{0, 0, 0, 100, 71, 0}, Target: 21542,
		Skills: map[int]int{5317: 5, 5321: 5, 5312: 10, 2286: 10, 83: 10}, Pet: 9097, PetIntimacy: 996,
		Equip: map[string]calc.Equip{calc.Weapon: {Item: 510018, Refine: 13}, calc.ShWeapon: {Item: 24594}, calc.ShArmor: {Item: 24584},
			calc.ShShield: {Item: 24585}, calc.ShShoes: {Item: 24586}, calc.ShAccR: {Item: 24587}, calc.ShAccL: {Item: 24588}}}
	calc.Normalize(&b, c)
	b.Atk.States[calc.StateKeyOf("Auto Shadow Spell")] = 10
	d := v.Build(b, "pt").D
	want := map[string][2]float64{"Fenda do Abismo": {5, .05}, "Invocação do Abismo": {5, .15}, "Onda Psíquica": {3, .07},
		"Chuva de Meteoros": {7, .15}, "Lanças de Fogo": {3, .06}}
	sum := 0.0
	for _, a := range d.Autocasts {
		w, ok := want[a.Name]
		if !ok || float64(a.Lv) != w[0] || a.On != "Ataque básico" {
			t.Errorf("cast %+v, want %v", a, w)
			continue
		}
		if a.Limited { // the orbs: one a second
			w[1] = 1 / d.Timing.PerSec
		}
		if math.Abs(a.Rate-w[1]) > 1e-9 {
			t.Errorf("%s: rate %v, want %v", a.Name, a.Rate, w[1])
		}
		sum += a.Rate * a.Expected
	}
	if len(d.Autocasts) != len(want) {
		t.Errorf("casts %+v", d.Autocasts)
	}
	if d.Dmg.Expected <= sum || d.Dmg.Expected > sum*1.05 {
		t.Errorf("expected %.0f, casts %.0f", d.Dmg.Expected, sum)
	}
	b.Atk.States[calc.StateKeyOf("From the Abyss")] = -1 // turned off
	if n := len(v.Build(b, "pt").D.Autocasts); n != 3 {
		t.Errorf("Invocação do Abismo off: %d casts, want 3", n)
	}
}

// TestAutocastItems: items whose casts did not reach the damage: aimed at
// the user (Cristal Invernal), old spells no class has a formula for
// (Espíritos Anciões, Bolas de Fogo, Golpe Fulminante), and the casts of a
// transformation, with its effect on.
func TestAutocastItems(t *testing.T) {
	c, v := stressCatalog(t)
	for _, x := range []struct {
		slot  string
		equip calc.Equip
		want  []string
	}{
		{calc.Garment, calc.Equip{Item: 480063, Refine: 11, Cards: [4]int{0, 0, 0, 311221}}, []string{"Chuva de Meteoros", "Onda Psíquica"}},
		{calc.HeadLow, calc.Equip{Item: 420003}, []string{"Espíritos Anciões"}},
		{calc.AccRight, calc.Equip{Item: 2854}, []string{"Bolas de Fogo"}},
		{calc.ShWeapon, calc.Equip{Item: 24725, Refine: 10}, []string{"Golpe Fulminante"}},
		{calc.HeadTop, calc.Equip{Item: 19265, Refine: 10}, []string{"Lanças de Fogo", "Lanças de Gelo", "Relâmpago", "Tempestade de Raios", "Chamas de Hela"}},
	} {
		b := calc.Build{Job: 4260, BaseLv: 250, JobLv: 50, Stats: [6]int{100, 100, 100, 100, 100, 100}, Target: 1002,
			Equip: map[string]calc.Equip{calc.Weapon: {Item: 510018, Refine: 10}, x.slot: x.equip}}
		calc.Normalize(&b, c)
		if b.Buffs == nil {
			b.Buffs = map[string]int{}
		}
		for _, e := range calc.Compute(b, c).ItemEffects {
			b.Buffs[e.Key] = 1
		}
		got := map[string]bool{}
		for _, a := range v.Build(b, "pt").D.Autocasts {
			got[a.Name] = a.Rate*a.Expected > 0
		}
		for _, w := range x.want {
			if !got[w] {
				t.Errorf("item %d: no %s in %v", x.equip.Item, w, got)
			}
		}
	}
}
