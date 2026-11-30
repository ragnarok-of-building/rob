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
