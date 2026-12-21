package calc

import (
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// TestCostumeStonePositions: a costume keeps its slot's stone in any position (a
// lower costume's sits in the 3rd) and the older stones that name no slot;
// another slot's stone goes.
func TestCostumeStonePositions(t *testing.T) {
	c := novice()
	c.Items[31844] = &gamedata.Item{ID: 31844, Type: "Armor", Locations: []string{CosLow}}
	c.Items[29434] = &gamedata.Item{ID: 29434, Type: "Card", SubType: "Enchant", Locations: []string{CosLow}}
	c.Items[29432] = &gamedata.Item{ID: 29432, Type: "Card", SubType: "Enchant", Locations: []string{CosTop}}
	c.Items[29046] = &gamedata.Item{ID: 29046, Type: "Card", SubType: "Enchant"}
	for _, tc := range []struct{ in, want [4]int }{
		{[4]int{0, 0, 29434, 0}, [4]int{0, 0, 29434, 0}},
		{[4]int{0, 0, 29046, 0}, [4]int{0, 0, 29046, 0}},
		{[4]int{29432, 0, 0, 0}, [4]int{}},
	} {
		b := Build{Job: 0, BaseLv: 1, JobLv: 1, Equip: map[string]Equip{CosLow: {Item: 31844, Cards: tc.in}}}
		Normalize(&b, c)
		if got := b.Equip[CosLow].Cards; got != tc.want {
			t.Errorf("stones %v kept as %v, want %v", tc.in, got, tc.want)
		}
	}
}

// TestCostumeStonesAcrossSlots: a costume that covers upper, middle and
// lower is worn once but keeps each position's stone in that slot (a
// Guerrilheiro replay: Capuz de Gato Preto with Alcance Topo, Meio and
// Baixo, 3% long-range damage each and 6% more as a set). Every slot's
// stone counts, and so does the set; a stone that names no slot and sits in
// every slot counts once.
func TestCostumeStonesAcrossSlots(t *testing.T) {
	c := novice()
	c.Items[440006] = &gamedata.Item{ID: 440006, Type: "Armor", Locations: []string{CosTop, CosMid, CosLow}}
	c.Items[310325] = &gamedata.Item{ID: 310325, Type: "Card", SubType: "Enchant", Locations: []string{CosTop}, Script: "bonus bLongAtkRate,3;"}
	c.Items[310330] = &gamedata.Item{ID: 310330, Type: "Card", SubType: "Enchant", Locations: []string{CosMid}, Script: "bonus bLongAtkRate,3;"}
	c.Items[310326] = &gamedata.Item{ID: 310326, Type: "Card", SubType: "Enchant", Locations: []string{CosLow}, Script: "bonus bLongAtkRate,3;"}
	c.Items[29046] = &gamedata.Item{ID: 29046, Type: "Card", SubType: "Enchant", Script: "bonus bAspdRate,1;"}
	c.Combos = []gamedata.Combo{{Items: []int{310325, 310326, 310330}, Script: "bonus bLongAtkRate,6;"}}
	all := [4]int{310325, 310330, 310326, 29046}
	b := Build{Job: 0, BaseLv: 1, JobLv: 1, Equip: map[string]Equip{
		CosTop: {Item: 440006, Cards: all}, CosMid: {Item: 440006, Cards: all}, CosLow: {Item: 440006, Cards: all},
	}}
	Normalize(&b, c)
	r := Compute(b, c)
	if got := r.Bonuses["bLongAtkRate"]; got != 15 {
		t.Errorf("long-range damage %d%%, want 3 stones × 3 + set 6 = 15", got)
	}
	if got := r.Bonuses["bAspdRate"]; got != 1 {
		t.Errorf("a stone in every slot counted %d times, want once", got)
	}
}
