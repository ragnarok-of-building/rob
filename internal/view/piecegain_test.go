package view

import (
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// TestPieceGains: each piece of a comparison measured alone.
func TestPieceGains(t *testing.T) {
	s, c, b := extraCatalog(t)
	c.Items[4800] = &gamedata.Item{ID: 4800, Name: gamedata.Text{"pt": "Carta Forte"}, Type: "Card", Locations: []string{"Right_Hand"}, Script: "bonus bBaseAtk,200;"}
	c.Items[5800] = &gamedata.Item{ID: 5800, Name: gamedata.Text{"pt": "Chapéu Fraco"}, Type: "Armor", Locations: []string{calc.HeadTop}, Script: "bonus bBaseAtk,-5;"}
	v := &Views{s: s}
	w := b.Equip[calc.Weapon]
	w.Cards[0] = 4800
	over := map[string]*calc.Equip{calc.Weapon: &w, calc.HeadTop: {Item: 5800}}
	g := v.PieceGains(b, over, []string{calc.Weapon, calc.HeadTop}, "pt")
	if !g[calc.Weapon].Up || !g[calc.HeadTop].Down {
		t.Errorf("gains %+v", g)
	}
	b.Target = 0
	if v.PieceGains(b, over, []string{calc.Weapon, calc.HeadTop}, "pt") != nil {
		t.Error("gains without a target")
	}
}
