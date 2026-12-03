package view

import (
	"math"
	"path/filepath"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// The Mapa tab gives each monster of the map what the Resumo gives it as
// the target, and sums the map up.
func TestMapDamage(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	if c.MapByCode("jor_ab02") == nil {
		t.Skip("catalog without maps")
	}
	v, _ := New(Options{Catalog: c})
	b := v.NewBuild(4302) // Mestre Celestial
	b.Stats = [6]int{120, 1, 80, 80, 120, 120}
	b.Skills = map[int]int{}
	for _, s := range calc.ChainSkills(c, 4302) {
		b.Skills[s.ID] = s.MaxLv
		if s.Code == "SKE_STAR_CANNON" {
			b.Atk = calc.AttackChoice{Skill: s.ID, Level: s.MaxLv}
		}
	}
	b.Target = 21539 // Discarded Intermediate Rgan
	if got := v.MapOfTarget(b.Target); got != "jor_ab02" {
		t.Fatalf("MapOfTarget = %q, want jor_ab02 (Poço Abandonado 2º Andar)", got)
	}
	mv := v.MapDamage(b, "jor_ab02", "pt")
	if mv == nil || len(mv.Rows) != 5 || mv.Total != 270 || mv.Kinds != 5 {
		t.Fatalf("map: %+v", mv)
	}
	targets := 0
	for _, r := range mv.Rows {
		if r.IsTarget {
			targets++
		}
		nb := b
		nb.Target = r.ID
		d := v.Build(nb, "pt").D
		if math.Abs(r.Expected-d.Dmg.Expected) > 0.5 {
			t.Errorf("%s: map row %.0f, Resumo %.0f", r.Name, r.Expected, d.Dmg.Expected)
		}
		if want := int(math.Ceil(float64(r.HP) / math.Round(d.Dmg.Expected))); r.Uses != want {
			t.Errorf("%s: uses %d, want %d", r.Name, r.Uses, want)
		}
	}
	if targets != 1 {
		t.Errorf("%d rows marked as the target, want 1", targets)
	}
	if mv.OneUse > mv.Total || mv.AvgUses < 1 {
		t.Errorf("summary: one use %d of %d, average %.2f", mv.OneUse, mv.Total, mv.AvgUses)
	}
	// The element row shows when the Resumo's does (not for a skill with
	// its own element), with one element in use and at most one marked best.
	for _, atk := range []calc.AttackChoice{b.Atk, {}} {
		b.Atk = atk
		mv := v.MapDamage(b, "jor_ab02", "pt")
		own := v.Build(b, "pt").D.Converters
		if (len(own) == 0) != (len(mv.Converters) == 0) {
			t.Errorf("skill %d: map element row %d elements, Resumo %d", atk.Skill, len(mv.Converters), len(own))
		}
		if len(mv.Converters) == 0 {
			continue
		}
		selected, best := 0, 0
		for _, cv := range mv.Converters {
			if cv.Selected {
				selected++
			}
			if cv.Best {
				best++
			}
			if cv.Pct < 0 || cv.Pct > 200 {
				t.Errorf("%s: map average %d%%", cv.Element, cv.Pct)
			}
		}
		if len(mv.Converters) != 10 || selected != 1 || best > 1 {
			t.Errorf("skill %d converters: %d, %d selected, %d best", atk.Skill, len(mv.Converters), selected, best)
		}
	}
	if v.MapDamage(b, "no_such_map", "pt") != nil {
		t.Error("an unknown map has a view")
	}
}

func TestSortMapRows(t *testing.T) {
	rows := []MapRow{
		{ID: 1, Uses: 2, Expected: 50, Count: 70},
		{ID: 2, NoData: true, Count: 100},
		{ID: 3, Uses: 1, Expected: 40, Count: 10},
		{ID: 4, Uses: 0, Expected: 0, Count: 5}, // no damage
		{ID: 5, Uses: 1, Expected: 60, Count: 60},
	}
	order := func() []int {
		var ids []int
		for _, r := range rows {
			ids = append(ids, r.ID)
		}
		return ids
	}
	for by, want := range map[string][]int{
		MapSortUses:   {5, 3, 1, 4, 2},
		MapSortDamage: {5, 1, 3, 4, 2},
		MapSortCount:  {1, 5, 3, 4, 2},
	} {
		SortMapRows(rows, by)
		got := order()
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: %v, want %v", by, got, want)
				break
			}
		}
	}
}

// The Ecosferas have no entrance of their own on the map list: the search
// finds them through Varmundt's mansion, the map the wiki gives.
func TestSearchMapsByEntrance(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil || len(c.MapGates) == 0 {
		t.Skip("catalog without map entrances")
	}
	v, _ := New(Options{Catalog: c})
	want := map[string]bool{"bl_ice": true, "bl_lava": true, "bl_grass": true, "bl_death": true}
	for _, ch := range v.SearchMaps("ba_in01", 0, "pt") {
		if want[ch.Code] {
			if ch.Via != "ba_in01" {
				t.Errorf("%s found without its entrance: %+v", ch.Code, ch)
			}
			delete(want, ch.Code)
		}
	}
	if len(want) > 0 {
		t.Errorf("ba_in01 does not give %v", want)
	}
}

func TestSortMapRowsByGain(t *testing.T) {
	rows := []MapRow{
		{ID: 1, Expected: 100},
		{ID: 2, NoData: true},
		{ID: 3, Expected: 100},
		{ID: 4, Expected: 0},
		{ID: 5, Expected: 200},
	}
	other := &MapView{Rows: []MapRow{{ID: 1, Expected: 105}, {ID: 3, Expected: 130}, {ID: 5, Expected: 180}}}
	SortMapRowsByGain(rows, other)
	want := []int{3, 1, 5, 4, 2} // +30%, +5%, −10%, no damage, no data
	for i, r := range rows {
		if r.ID != want[i] {
			t.Fatalf("order %v, want %v", rows, want)
		}
	}
}
