package view

import (
	"os"
	"slices"
	"strings"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// TestCardSets: Comparar conjuntos lists a piece with the card of its set,
// the card going in a free position of the worn item that takes it.
func TestCardSets(t *testing.T) {
	const path = "../../data/gen/catalog.json.gz"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no generated catalog")
	}
	c, err := gamedata.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	v := testViews(t, c)
	b := v.DefaultBuild()
	b.Job, b.BaseLv = 4252, 250
	b.Equip = map[string]calc.Equip{calc.Shoes: {Item: 470071, Refine: 11}} // Bota Desconhecida FOR [1]
	var found *GearSet
	n := 0
	for _, s := range v.GearSets(b, "pt") {
		if s.Cards {
			n++
		}
		if strings.Contains(s.Name, "Bebê Lobo") && strings.Contains(s.Name, "Carta Fofinho") {
			s := s
			found = &s
		}
	}
	t.Logf("%d sets with cards", n)
	if found == nil {
		t.Fatal("no Bebê Lobo + Carta Fofinho set")
	}
	var shoes *SetPiece
	for i := range found.Pieces {
		if found.Pieces[i].Slot == calc.Shoes {
			shoes = &found.Pieces[i]
		}
	}
	if shoes == nil || shoes.Item != 470071 || shoes.Cards == nil || shoes.Cards[0] != 27152 {
		t.Fatalf("shoes piece %+v, want the worn boots with Carta Fofinho", shoes)
	}
	nb := v.SetBuild(b, found.Pieces)
	if nb.Equip[calc.HeadLow].Item != 410706 || nb.Equip[calc.Shoes].Cards[0] != 27152 || nb.Equip[calc.Shoes].Refine != 11 {
		t.Fatalf("set build: lower %d, shoes %+v", nb.Equip[calc.HeadLow].Item, nb.Equip[calc.Shoes])
	}
}

// TestCardsOnlySets: a set of cards alone shows only when every card has an
// item with card positions to go in, worn or in the equipment comparison;
// it changes no piece, only the cards.
func TestCardsOnlySets(t *testing.T) {
	const path = "../../data/gen/catalog.json.gz"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no generated catalog")
	}
	c, err := gamedata.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	v := testViews(t, c)
	const triton, dramoh = 300144, 300150 // Carta Tritão Abismal (shoes) + Carta Dramoh Abismal (headgear)
	b := v.DefaultBuild()
	b.Job, b.BaseLv = 4252, 250
	job := c.Jobs[b.Job]
	hat := 0 // a top headgear with a card position the class wears
	for id, it := range c.Items {
		if it.Type == "Armor" && it.Slots > 0 && calc.Fits(it, calc.HeadTop) && !it.HasLocation(calc.HeadMid) && job.CanEquip(it) && it.EquipLvMin <= b.BaseLv && (hat == 0 || id < hat) {
			hat = id
		}
	}
	if hat == 0 {
		t.Skip("no slotted top headgear")
	}
	find := func(sets []GearSet) *GearSet {
		for i := range sets {
			if sets[i].OnlyCards && strings.Contains(sets[i].Key, "300144") && strings.Contains(sets[i].Key, "300150") {
				return &sets[i]
			}
		}
		return nil
	}
	b.Equip = map[string]calc.Equip{calc.Shoes: {Item: 470071, Refine: 11, Cards: [4]int{4097}}} // Bota Desconhecida FOR [1], with a card
	if find(v.GearSets(b, "pt")) != nil {
		t.Fatal("offered with no headgear for Carta Dramoh Abismal")
	}
	// The headgear in the equipment comparison is enough.
	cmp := cloneBuild(b)
	cmp.Equip[calc.HeadTop] = calc.Equip{Item: hat}
	set := find(v.GearSets(b, "pt", cmp))
	if set == nil {
		t.Fatal("not offered with the headgear in comparison")
	}
	nb := v.SetBuild(b, set.Pieces)
	if got := nb.Equip[calc.Shoes]; got.Item != 470071 || got.Refine != 11 || got.Cards[0] != triton {
		t.Errorf("shoes %+v: want the same boots with Carta Tritão Abismal in place of the other card", got)
	}
	if got := nb.Equip[calc.HeadTop]; got.Item != hat || !slices.Contains(got.Cards[:], dramoh) {
		t.Errorf("headgear %+v: want item %d with Carta Dramoh Abismal", got, hat)
	}
	// Worn: offered without a comparison, and a card already there stays.
	b.Equip[calc.HeadTop] = calc.Equip{Item: hat, Cards: [4]int{dramoh}}
	set = find(v.GearSets(b, "pt"))
	if set == nil {
		t.Fatal("not offered with both items worn")
	}
	if nb := v.SetBuild(b, set.Pieces); nb.Equip[calc.HeadTop].Cards[0] != dramoh {
		t.Errorf("headgear cards %v: the worn Dramoh moved", nb.Equip[calc.HeadTop].Cards)
	}
}
