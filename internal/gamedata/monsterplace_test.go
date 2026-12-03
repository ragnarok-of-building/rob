package gamedata

import "testing"

// The Ecosphere's monsters have no card, so no local name: the search finds
// them by their place, under the client's name and the ones players use.
func TestSearchMonstersEcosphere(t *testing.T) {
	c := &Catalog{
		Monsters: map[int]*Monster{
			21548: {ID: 21548, Name: "Cornus of Prairie", Level: 254},
			21579: {ID: 21579, Name: "Lord of Death", Level: 260},
			21927: {ID: 21927, Name: "Temple Valkyrie Randgris", Level: 260},
			22140: {ID: 22140, Name: "Deep Anolian", Level: 263},
			1002:  {ID: 1002, Name: "Poring", Level: 1},
		},
		MonsterStubs: map[int]string{22252: "BIO_DUNEYRR"},
	}
	ids := func(q string) map[int]bool {
		out := map[int]bool{}
		for _, m := range c.SearchMonsters(q, 50) {
			out[m.ID] = true
		}
		return out
	}
	for _, q := range []string{"ecosfera", "bioesfera", "biosfera de varmund", "Varmundt", "biosphere"} {
		got := ids(q)
		for _, id := range []int{21548, 21579, 21927, 22140, 22252} {
			if !got[id] {
				t.Errorf("%q: %d missing", q, id)
			}
		}
		if got[1002] {
			t.Errorf("%q: Poring found", q)
		}
	}
	if got := ids("ecosfera cemiterio"); !got[21579] || got[21548] {
		t.Errorf("ecosfera cemiterio: %v", got)
	}
	if got := ids("bioesfera templo"); !got[21927] || got[21548] {
		t.Errorf("bioesfera templo: %v", got)
	}
	if p := MonsterPlace(21555).Get("pt"); p != "Ecosfera de Varmunt - Pradaria" {
		t.Errorf("place of 21555: %q", p)
	}
}
