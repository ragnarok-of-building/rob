package clientimport

import (
	"slices"
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// TestCostumeStones: a stone takes the position its name ends with
// ("(Dual)" is the garment's second); one that names none takes its Loja
// Fashion stone item's, matched by LATAM name; other enchants keep none.
func TestCostumeStones(t *testing.T) {
	item := func(id int, typ, pt, latam string) *gamedata.Item {
		return &gamedata.Item{ID: id, Type: typ, SubType: map[bool]string{true: "Enchant"}[typ == "Card"],
			Name: gamedata.Text{"pt": pt}, LatamName: latam}
	}
	c := &gamedata.Catalog{Items: map[int]*gamedata.Item{
		29056:  item(29056, "Card", "Fixa 1", "Fixed Casting Stone"),
		25067:  item(25067, "Etc", "Pedra de Fixa -0,5 (Capa)", "Fixed Casting Stone"),
		310658: item(310658, "Card", "Fixa -0,1 (Dual)", "Minor Fixed Cast Reduction (Dual)"),
		29046:  item(29046, "Card", "Ganância", "Greed"),
		25062:  item(25062, "Etc", "Pedra de Ganância (Baixo)", "Greed"),
		4882:   item(4882, "Card", "Mestre II (Meio)", ""),
		4700:   item(4700, "Card", "FOR +1", "STR +1"),
	}}
	CostumeStones(c)
	for id, want := range map[int]string{29056: "Costume_Garment", 310658: "Costume_Garment", 29046: "Costume_Head_Low", 4882: "Costume_Head_Mid", 4700: "", 25067: ""} {
		got := ""
		if l := c.Items[id].Locations; len(l) > 0 {
			got = l[0]
		}
		if got != want || len(c.Items[id].Locations) > 1 {
			t.Errorf("%d %s: %v, want %q", id, c.Items[id].Name["pt"], c.Items[id].Locations, want)
		}
	}
	if CostumeStones(c); !slices.Equal(c.Items[29056].Locations, []string{"Costume_Garment"}) {
		t.Errorf("second run: %v", c.Items[29056].Locations)
	}
}
