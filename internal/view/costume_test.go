package view

import (
	"testing"

	"ragnarok-of-building/internal/calc"
)

// TestGarmentDualStone: a costume garment shows two stone positions and
// keeps Fixa -0,3 with Fixa -0,1 (Dual), whose set takes 0,3 s more:
// -0,7 s of fixed cast in all.
func TestGarmentDualStone(t *testing.T) {
	c, v := stressCatalog(t)
	for _, id := range []int{29154, 310658, 29056} {
		if it := c.Items[id]; it == nil || !calc.CardFits(it, calc.CosGarment) {
			t.Fatalf("stone %d does not fit the costume garment", id)
		}
	}
	b := calc.Build{Job: 4306, BaseLv: 250, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1},
		Equip: map[string]calc.Equip{calc.CosGarment: {Item: 20506, Cards: [4]int{29154, 310658}}}}
	bv := v.Build(b, "pt")
	if got := bv.Build.Equip[calc.CosGarment].Cards; got != [4]int{29154, 310658} {
		t.Fatalf("stones kept as %v", got)
	}
	if got := bv.R.Bonuses["bFixedCast"]; got != -700 {
		t.Errorf("fixed cast %d ms, want -700", got)
	}
	for _, sv := range bv.Costume {
		if sv.Key == calc.CosGarment && len(sv.Cards) != 2 {
			t.Errorf("garment shows %d stone positions, want 2", len(sv.Cards))
		}
	}
}
