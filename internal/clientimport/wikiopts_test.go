package clientimport

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// TestWikiItemOpts: bROWiki's texts find the client's options (wording,
// accents, placeholders), and an item in two tables takes both.
func TestWikiItemOpts(t *testing.T) {
	opt := func(id int, v, name string) *gamedata.RandomOpt {
		return &gamedata.RandomOpt{ID: id, Var: v, Name: gamedata.Text{"pt": name}}
	}
	c := &gamedata.Catalog{
		Items: map[int]*gamedata.Item{420220: {ID: 420220, Type: "Armor"}, 101666: {ID: 101666, Type: "Etc"}},
		RandomOpts: map[int]*gamedata.RandomOpt{
			3: opt(3, "VAR_STRAMOUNT", "FOR +%d"), 4: opt(4, "VAR_AGIAMOUNT", "AGI +%d"),
			24: opt(24, "VAR_CRITICALSUCCESSVALUE", "CRÍT +%d"), 166: opt(166, "RANGE_ATTACK_DAMAGE_TARGET", "Dano físico a distância +%d%%"),
			39: opt(39, "ATTR_WEAPON_WATER", "Dano físico contra alvo de Água +%d%%"), 41: opt(41, "ATTR_WEAPON_GROUND", "Dano físico contra alvo de Terra +%d%%"),
			172: opt(172, "DEC_SPELL_SP", "Custo de SP das habilidades -%d%%"),
			76: opt(76, "BODY_ATTR_NOTHING", "Propriedade Neutro"), 175: opt(175, "WEAPON_ATTR_NOTHING", "Propriedade Neutro"),
		},
	}
	tables := `[
	 {"combiner": "Fofoca de Loki", "items": [420220, 101666], "positions": [
	   [{"text": "FOR +1~5.", "min": 1, "max": 5}, {"text": "CRI +1~5.", "min": 1, "max": 5}],
	   [{"text": "Dano físico a distância +1~7%.", "min": 1, "max": 7}, {"text": "Custo de SP -3~10%.", "min": 3, "max": 10}]]},
	 {"combiner": "outro", "items": [420220], "positions": [
	   [{"text": "rowspan=2 | AGI +1~3.", "min": 1, "max": 3}, {"text": "FOR +2~8.", "min": 2, "max": 8}],
	   [{"text": "Dano físico contra oponentes [PROP.] +1~7%.", "min": 1, "max": 7}, {"text": "Armadura de propriedade Neutro", "min": 0, "max": 0}, {"text": "Algo que não existe +1", "min": 1, "max": 1}]]}
	]`
	path := filepath.Join(t.TempDir(), "randomopts.json")
	if err := os.WriteFile(path, []byte(tables), 0o644); err != nil {
		t.Fatal(err)
	}
	n, unmatched, err := WikiItemOpts(c, path)
	if err != nil || n != 1 {
		t.Fatalf("n %d err %v", n, err)
	}
	if !slices.Equal(unmatched, []string{"Algo que não existe +1"}) {
		t.Errorf("unmatched: %v", unmatched)
	}
	if c.ItemOpts[101666] != nil {
		t.Error("a non-equipment item got options")
	}
	pos := c.ItemOpts[420220].Positions
	ids := func(p []gamedata.OptRange) []int {
		var out []int
		for _, r := range p {
			out = append(out, r.ID)
		}
		return out
	}
	if len(pos) != 2 || !slices.Equal(ids(pos[0]), []int{3, 4, 24}) || !slices.Equal(ids(pos[1]), []int{39, 41, 76, 166, 172}) {
		t.Fatalf("positions: %+v", pos)
	}
	if pos[0][0] != (gamedata.OptRange{ID: 3, Min: 1, Max: 8}) { // FOR widened by the second table
		t.Errorf("FOR: %+v", pos[0][0])
	}
	if r := pos[1][2]; r.ID != 76 || r.Max != 1 { // the armor's element, not the weapon's; no value
		t.Errorf("armor element: %+v", r)
	}
}
