package gamedata

import (
	"sort"
	"strings"
	"sync"
)

// Map is a map that has monsters, from the LATAM client's navigation list
// (navi_mob_br.lub): its code, its name in the client's languages and the
// monsters that spawn there, with how many of each.
type Map struct {
	Code string   `json:"c"`
	Name Text     `json:"n,omitempty"`
	Mobs []MapMob `json:"m"`
}

// MapMob is a monster of a map and how many of it spawn there.
type MapMob struct {
	ID    int `json:"i"`
	Count int `json:"n"`
	// Boss: the navigation list's boss entry (an MVP or a mini boss).
	Boss bool `json:"b,omitempty"`
}

// NameIn is the map's name in language l, or its code when the client has
// none.
func (m *Map) NameIn(l string) string {
	if s := m.Name.Get(l); s != "" {
		return s
	}
	return m.Code
}

// Total is how many monsters spawn on the map.
func (m *Map) Total() int {
	n := 0
	for _, x := range m.Mobs {
		n += x.Count
	}
	return n
}

// MapGate is a map without monsters (a town, a hall such as Varmundt's
// mansion) and the maps with monsters its warps lead to straight away,
// from the client's navigation links (navi_link_br.lub). The map search
// finds the maps behind an entrance by the entrance's code or name.
type MapGate struct {
	Code string   `json:"c"`
	Name Text     `json:"n,omitempty"`
	To   []string `json:"t"`
}

// NameIn is the entrance's name in language l, or its code.
func (g *MapGate) NameIn(l string) string {
	if s := g.Name.Get(l); s != "" {
		return s
	}
	return g.Code
}

// MapHit is a map the search found; Via is the entrance it was found
// through (nil when found by its own code, name or monsters).
type MapHit struct {
	Map *Map
	Via *MapGate
}

type mapIndex struct {
	once  sync.Once
	byMob map[int][]*Map
	code  map[string]*Map
}

func (c *Catalog) mapIdx() *mapIndex {
	c.maps.once.Do(func() {
		c.maps.byMob = map[int][]*Map{}
		c.maps.code = map[string]*Map{}
		for _, m := range c.Maps {
			c.maps.code[m.Code] = m
			for _, x := range m.Mobs {
				c.maps.byMob[x.ID] = append(c.maps.byMob[x.ID], m)
			}
		}
	})
	return &c.maps
}

// MapByCode is the map with that code; nil when the client lists none.
func (c *Catalog) MapByCode(code string) *Map {
	return c.mapIdx().code[strings.ToLower(code)]
}

// MapsOf lists the maps a monster spawns on, the ones with the most of it
// first.
func (c *Catalog) MapsOf(mob int) []*Map {
	ms := append([]*Map(nil), c.mapIdx().byMob[mob]...)
	count := func(m *Map) int {
		for _, x := range m.Mobs {
			if x.ID == mob {
				return x.Count
			}
		}
		return 0
	}
	sort.SliceStable(ms, func(i, j int) bool {
		if a, b := count(ms[i]), count(ms[j]); a != b {
			return a > b
		}
		return ms[i].Code < ms[j].Code
	})
	return ms
}

// SearchMaps finds maps by name (any language), code ("jor_ab02", or part
// of it) or the name of a monster on them, best matches first: code, then
// name, then monster; then the maps behind an entrance found by its code
// or name ("ba_in01" gives the Ecosferas). An empty query finds nothing.
func (c *Catalog) SearchMaps(query, l string, limit int) []MapHit {
	words := strings.Fields(Normalize(query))
	if len(words) == 0 {
		return nil
	}
	type hit struct {
		MapHit
		rank int
	}
	var hits []hit
	found := map[string]bool{}
	for _, m := range c.Maps {
		rank := -1
		switch {
		case containsAll(strings.ToLower(m.Code), words):
			rank = 0
		case containsAll(Normalize(nameWords(m.Name)), words):
			rank = 1
		case containsAll(c.mobWords(m), words):
			rank = 2
		}
		if rank >= 0 {
			hits = append(hits, hit{MapHit{Map: m}, rank})
			found[m.Code] = true
		}
	}
	for _, g := range c.MapGates {
		if !containsAll(strings.ToLower(g.Code), words) && !containsAll(Normalize(nameWords(g.Name)), words) {
			continue
		}
		for _, code := range g.To {
			if m := c.MapByCode(code); m != nil && !found[code] {
				found[code] = true
				hits = append(hits, hit{MapHit{Map: m, Via: g}, 3})
			}
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].rank != hits[j].rank {
			return hits[i].rank < hits[j].rank
		}
		a, b := Normalize(hits[i].Map.NameIn(l)), Normalize(hits[j].Map.NameIn(l))
		if a != b {
			return a < b
		}
		return hits[i].Map.Code < hits[j].Map.Code
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]MapHit, len(hits))
	for i, h := range hits {
		out[i] = h.MapHit
	}
	return out
}

func nameWords(t Text) string {
	var s []string
	for _, n := range t {
		s = append(s, n)
	}
	return strings.Join(s, " ")
}

// mobWords are the names of a map's monsters, in every language,
// normalized for the search.
func (c *Catalog) mobWords(m *Map) string {
	var s []string
	for _, x := range m.Mobs {
		if mon := c.Monster(x.ID); mon != nil {
			for _, l := range Langs {
				s = append(s, mon.NameIn(l))
			}
		} else if a := c.MonsterStubs[x.ID]; a != "" {
			s = append(s, strings.ReplaceAll(a, "_", " "))
		}
	}
	return Normalize(strings.Join(s, " "))
}
