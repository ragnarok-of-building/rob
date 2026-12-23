package view

import (
	"math"
	"path/filepath"
	"slices"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// Chuva de Meteoritos: a use is every fall and explosion that lands, not one
// meteor; the picked hits count in the damage window, the table and the
// cycle, whichever skill the window shows.
func TestSkillParts(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	v, _ := New(Options{Catalog: c})
	b := v.NewBuild(4307) // Hiperaprendiz
	b.Stats = [6]int{1, 1, 100, 130, 100, 1}
	b.Skills = map[int]int{}
	ids := map[string]int{}
	for _, s := range calc.ChainSkills(c, 4307) {
		b.Skills[s.ID] = s.MaxLv
		ids[s.Code] = s.ID
	}
	rain, frost, zone := ids["HN_METEOR_STORM_BUSTER"], ids["HN_JACK_FROST_NOVA"], ids["HN_GROUND_GRAVITATION"]
	b.Target = 21539 // Discarded Intermediate Rgan
	at := func(b calc.Build, skill, variant int) damageView {
		b.Atk = calc.AttackChoice{Skill: skill, Level: b.Skills[skill], Variant: variant}
		return v.Build(b, "pt").D
	}

	total, boom, fall := at(b, rain, 0), at(b, rain, 1), at(b, rain, 2)
	if !slices.Equal(total.Variants, []string{"Total por uso", "Explosão", "Queda"}) {
		t.Fatalf("lines %v", total.Variants)
	}
	if want := []calc.PartHits{{Name: "Quedas", N: 3, Max: 6}, {Name: "Explosões", N: 6, Max: 6}}; !slices.Equal(total.Parts, want) {
		t.Errorf("parts %v, want %v", total.Parts, want)
	}
	if want := 3*fall.Dmg.Avg + 6*boom.Dmg.Avg; total.Dmg.Avg != want || total.Dmg.Hits != 9 || fall.Dmg.Avg <= boom.Dmg.Avg {
		t.Errorf("a use does %d in %d hits, want %d in 9 (fall %d, explosion %d)", total.Dmg.Avg, total.Dmg.Hits, want, fall.Dmg.Avg, boom.Dmg.Avg)
	}

	b.Cycle = []int{rain, frost}
	b.Landed = map[int][]int{rain: {6, 9}} // past the 6 meteors there are
	b.Atk = calc.AttackChoice{Skill: frost, Level: 10}
	bv := v.Build(b, "pt")
	want := float64(6*fall.Dmg.Avg + 6*boom.Dmg.Avg)
	if st := bv.Cycle.Steps[0]; math.Abs(st.Expected-want) > 1 || len(st.Parts) != 2 || st.Parts[1].N != 6 {
		t.Errorf("cycle step %+v, want damage %.0f", st, want)
	}
	if dmg, _, ok := v.s.cycleDamage(b, calc.Compute(b, c)); !ok || math.Abs(dmg-bv.Cycle.Damage) > 1 {
		t.Errorf("optimizer's lap %v, tab's %v", dmg, bv.Cycle.Damage)
	}

	for _, id := range []int{frost, zone} {
		d := at(b, id, 0)
		one, many := at(b, id, 1).Dmg, at(b, id, 2).Dmg
		if d.Dmg.Avg != one.Avg+many.Avg || one.Avg == 0 || many.Avg == 0 {
			t.Errorf("skill %d: a use does %d, want %d + %d", id, d.Dmg.Avg, one.Avg, many.Avg)
		}
	}
}
