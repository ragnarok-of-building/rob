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

// TestCostumeAcrossSlots: a costume that covers upper, middle and lower,
// put on in one slot, takes the three; each keeps the stone picked for it,
// and the three with their set count (3 × 3% + 6%). A build saved with the
// costume in one slot gets the others back.
func TestCostumeAcrossSlots(t *testing.T) {
	c, v := stressCatalog(t)
	const hood = 440006 // Capuz de Gato Preto
	stones := map[string]int{calc.CosTop: 310325, calc.CosMid: 310330, calc.CosLow: 310326}
	b := calc.Build{Job: 4306, BaseLv: 250, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1}}
	saved := b
	saved.Equip = map[string]calc.Equip{calc.CosTop: {Item: hood}}
	calc.Normalize(&saved, c)
	for name, nb := range map[string]calc.Build{"equipped": v.Swap(b, calc.CosMid, hood, -1), "saved": saved} {
		for _, sl := range []string{calc.CosTop, calc.CosMid, calc.CosLow} {
			if nb.Equip[sl].Item != hood {
				t.Fatalf("%s: %s holds %d", name, sl, nb.Equip[sl].Item)
			}
			nb = v.Swap(nb, sl, stones[sl], 0)
		}
		for sl, id := range stones {
			if got := nb.Equip[sl].Cards[0]; got != id {
				t.Errorf("%s: %s keeps stone %d, want %d", name, sl, got, id)
			}
		}
		if got := calc.Compute(nb, c).Bonuses["bLongAtkRate"]; got != 15 {
			t.Errorf("%s: long-range damage %d%%, want 15", name, got)
		}
		// Another costume over one of the slots takes the hood off whole.
		other := 0
		for id, it := range c.Items {
			if calc.Fits(it, calc.CosMid) && !calc.Fits(it, calc.CosTop) && !calc.Fits(it, calc.CosLow) {
				other = id
				break
			}
		}
		nb = v.Swap(nb, calc.CosMid, other, -1)
		if nb.Equip[calc.CosMid].Item != other || nb.Equip[calc.CosTop].Item != 0 || nb.Equip[calc.CosLow].Item != 0 {
			t.Errorf("%s: after swapping the middle: %v", name, nb.Equip)
		}
	}
}
