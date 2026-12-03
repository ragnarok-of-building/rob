package gamedata

import "testing"

func mapCatalog() *Catalog {
	return &Catalog{
		Monsters: map[int]*Monster{
			1002:  {ID: 1002, Name: "Poring"},
			21539: {ID: 21539, Name: "Discarded Intermediate Rgan"},
		},
		MonsterStubs: map[int]string{9999: "SOME_STUB"},
		Maps: []*Map{
			{Code: "jor_ab01", Name: Text{"pt": "Poço Abandonado 1º Andar"}, Mobs: []MapMob{{ID: 21538, Count: 70}}},
			{Code: "jor_ab02", Name: Text{"pt": "Poço Abandonado 2º Andar", "en": "Abandoned Pit 2F"}, Mobs: []MapMob{{ID: 21539, Count: 70}, {ID: 9999, Count: 1, Boss: true}}},
			{Code: "prt_fild08", Name: Text{"pt": "Arredores de Prontera (8)"}, Mobs: []MapMob{{ID: 1002, Count: 140}}},
			{Code: "prt_fild09", Mobs: []MapMob{{ID: 1002, Count: 200}}},
			{Code: "bl_ice", Name: Text{"pt": "Ecosfera - Geleira"}, Mobs: []MapMob{{ID: 1002, Count: 45}}},
		},
		MapGates: []*MapGate{
			{Code: "ba_in01", Name: Text{"pt": "Dentro da Mansão Varmunt"}, To: []string{"bl_ice", "jor_ab01"}},
		},
	}
}

func TestMapLookups(t *testing.T) {
	c := mapCatalog()
	if m := c.MapByCode("JOR_AB02"); m == nil || m.Total() != 71 {
		t.Fatalf("MapByCode: %+v", m)
	}
	if got := c.MapByCode("prt_fild09").NameIn("pt"); got != "prt_fild09" {
		t.Errorf("a map without a name shows its code, got %q", got)
	}
	// The map with the most of the monster first.
	if ms := c.MapsOf(1002); len(ms) != 3 || ms[0].Code != "prt_fild09" {
		t.Errorf("MapsOf(1002) = %v", mapCodes(ms))
	}
	if h := c.SearchMaps("ba_in01", "pt", 0); len(h) == 0 || h[0].Via == nil || h[0].Via.Code != "ba_in01" {
		t.Errorf("a map found through an entrance does not say which: %+v", h)
	}
	if h := c.SearchMaps("jor_ab", "pt", 0); len(h) == 0 || h[0].Via != nil {
		t.Errorf("a map found by its own code says it came through an entrance: %+v", h)
	}
	for q, want := range map[string][]string{
		"jor_ab":          {"jor_ab01", "jor_ab02"}, // part of the code
		"poco abandonado": {"jor_ab01", "jor_ab02"}, // no accents
		"pit":             {"jor_ab02"},             // another language
		"rgan":            {"jor_ab02"},             // a monster on it
		"some stub":       {"jor_ab02"},             // a monster known only by name
		"prontera 8":      {"prt_fild08"},
		"ba_in01":         {"bl_ice", "jor_ab01"}, // the maps behind an entrance
		"mansao varmunt":  {"bl_ice", "jor_ab01"},
		"ecosfera":        {"bl_ice"},
		"":                nil,
	} {
		if got := codes(c.SearchMaps(q, "pt", 0)); !equal(got, want) {
			t.Errorf("SearchMaps(%q) = %v, want %v", q, got, want)
		}
	}
}

func codes(hs []MapHit) []string {
	var out []string
	for _, h := range hs {
		out = append(out, h.Map.Code)
	}
	return out
}

func mapCodes(ms []*Map) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.Code)
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
