package view

import (
	"maps"
	"math"
	"sort"
	"strconv"
	"strings"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// The Resumo's Mapa tab: the build's main attack against every monster of
// one map (the client's navigation list), with what the whole map makes
// of the attack element.

// MapView is one map's monsters under the build's main attack.
type MapView struct {
	Code, Name string
	Kinds      int // monster types
	Total      int // monsters that spawn
	// OneUse: how many of the Total die in one use; AvgUses: the uses to
	// kill, averaged over every monster of the map (0 when none has data).
	OneUse  int
	AvgUses float64
	Rows    []MapRow
	// Cycle: the build has a cycle, so a row's damage, uses and DPS are a
	// lap of it ("uses" are laps).
	Cycle bool
	// Converters: every attack element, with the element table's %
	// averaged over the map (weighted by how many spawn), the one with the
	// most expected damage on the map marked Best.
	Converters []Converter
}

// MapRow is one monster of the map.
type MapRow struct {
	ID, Count int
	Boss      bool
	Name      string
	Level, HP int
	Race      string // translated
	Size      string // translated
	Element   string // calc element ("Water"...)
	ElementLv int
	EleLabel  string // "Água 3"
	// NoData: a monster the catalog knows only by name (its stats load
	// when it becomes the target).
	NoData   bool
	Expected float64 // damage per use, autocasts included
	Uses     int     // uses to kill (0 without damage)
	DPS      float64
	IsTarget bool
}

// MapChoice is a map in the map search.
type MapChoice struct {
	Code, Name   string
	Kinds, Total int
	LvMin, LvMax int
	// Target: how many of the build's target spawn there (0 when none).
	Target int
	// Via: the entrance the search found it through ("ba_in01", with its
	// name), when not found by its own code, name or monsters.
	Via, ViaName string
}

// MapOfTarget is the map the Mapa tab opens on: the one with the most of
// the target; "" when the target spawns on none.
func (v *Views) MapOfTarget(target int) string {
	if ms := v.s.opt.Catalog.MapsOf(target); len(ms) > 0 {
		return ms[0].Code
	}
	return ""
}

// MapName is the name of the map with that code (the code itself when the
// client has no name for it).
func (v *Views) MapName(code, l string) string {
	if m := v.s.opt.Catalog.MapByCode(code); m != nil {
		return m.NameIn(l)
	}
	return code
}

// TargetMaps lists the maps the target spawns on, the most of it first.
func (v *Views) TargetMaps(target int, l string) []MapChoice {
	var out []MapChoice
	for _, m := range v.s.opt.Catalog.MapsOf(target) {
		out = append(out, v.s.mapChoice(m, target, l))
	}
	return out
}

// SearchMaps finds maps by name, code or a monster on them.
func (v *Views) SearchMaps(query string, target int, l string) []MapChoice {
	var out []MapChoice
	for _, h := range v.s.opt.Catalog.SearchMaps(query, l, 40) {
		ch := v.s.mapChoice(h.Map, target, l)
		if h.Via != nil {
			ch.Via, ch.ViaName = h.Via.Code, h.Via.NameIn(l)
		}
		out = append(out, ch)
	}
	return out
}

func (s *Server) mapChoice(m *gamedata.Map, target int, l string) MapChoice {
	c := s.opt.Catalog
	ch := MapChoice{Code: m.Code, Name: m.NameIn(l), Kinds: len(m.Mobs), Total: m.Total()}
	for _, x := range m.Mobs {
		if x.ID == target {
			ch.Target = x.Count
		}
		mon := c.Monster(x.ID)
		if mon == nil || x.Boss {
			continue
		}
		if ch.LvMin == 0 || mon.Level < ch.LvMin {
			ch.LvMin = mon.Level
		}
		ch.LvMax = max(ch.LvMax, mon.Level)
	}
	return ch
}

// MapDamage is the build's main attack against every monster of the map
// with that code (nil when the client lists no such map). It does the
// work of one Resumo per monster, so callers run it in the background.
func (v *Views) MapDamage(b calc.Build, code, l string) *MapView {
	return v.s.mapDamage(b, code, l)
}

func (s *Server) mapDamage(b calc.Build, code, l string) *MapView {
	c := s.opt.Catalog
	m := c.MapByCode(code)
	if m == nil {
		return nil
	}
	calc.Normalize(&b, c)
	r := calc.Compute(b, c)
	mv := &MapView{Code: m.Code, Name: m.NameIn(l), Kinds: len(m.Mobs), Total: m.Total()}
	var usesSum, withData int
	var atk calc.Attack
	var mons []*gamedata.Monster
	for _, x := range m.Mobs {
		row := MapRow{ID: x.ID, Count: x.Count, Boss: x.Boss, IsTarget: x.ID == b.Target}
		mon := c.Monster(x.ID)
		if mon == nil {
			row.NoData = true
			row.Name = strings.ReplaceAll(c.MonsterStubs[x.ID], "_", " ")
			if row.Name == "" {
				row.Name = "#" + strconv.Itoa(x.ID)
			}
			mv.Rows = append(mv.Rows, row)
			continue
		}
		row.Name, row.Level, row.HP = mon.NameIn(l), mon.Level, mon.HP
		row.Race, row.Size = tr(l, racePT(mon.Race)), tr(l, sizePT[mon.Size])
		row.Element, row.ElementLv = mon.Element, mon.ElementLv
		row.EleLabel = tr(l, elementPT[mon.Element]) + " " + itoa(mon.ElementLv)
		nb := b
		nb.Target = x.ID
		d := s.damageView(nb, r, l)
		atk = d.atk
		row.Expected = d.Dmg.Expected
		if row.Expected <= 0 {
			row.Expected = float64(d.Dmg.Avg)
		}
		if row.Expected > 0 && mon.HP > 0 {
			row.Uses = int(math.Ceil(float64(mon.HP) / math.Round(row.Expected)))
		}
		row.DPS = row.Expected * d.Timing.PerSec
		// With a cycle: a lap of it per monster, and laps to kill.
		if dmg, lap, ok := s.cycleDamage(nb, r); ok {
			mv.Cycle = true
			row.Expected, row.DPS, row.Uses = dmg, 0, 0
			if lap > 0 {
				row.DPS = dmg * 1000 / lap
			}
			if dmg > 0 && mon.HP > 0 {
				row.Uses = int(math.Ceil(float64(mon.HP) / math.Round(dmg)))
			}
		}
		if row.Uses > 0 {
			withData += x.Count
			usesSum += row.Uses * x.Count
			if row.Uses == 1 {
				mv.OneUse += x.Count
			}
		}
		mons = append(mons, mon)
		mv.Rows = append(mv.Rows, row)
	}
	if withData > 0 {
		mv.AvgUses = float64(usesSum) / float64(withData)
	}
	mv.Converters = s.mapConverters(b, r, m, mons, atk, l)
	return mv
}

// mapConverters are the Resumo's attack elements for a whole map: each
// element's table % averaged over the map's monsters (weighted by how many
// spawn), the one doing the most expected damage over the map marked Best
// when it beats the attack's own element. Nil when no element changes
// anything (the skill's own element) or no monster has data.
func (s *Server) mapConverters(b calc.Build, r calc.Result, m *gamedata.Map, mons []*gamedata.Monster, atk calc.Attack, l string) []Converter {
	c := s.opt.Catalog
	if len(mons) == 0 {
		return nil
	}
	count := map[int]int{}
	for _, x := range m.Mobs {
		count[x.ID] = x.Count
	}
	// total expected damage over the map, each monster weighted
	over := func(bb calc.Build, a calc.Attack) (float64, string) {
		sum, ele := 0.0, ""
		for _, mon := range mons {
			d := calc.Damage(bb, r, c, mon, a)
			e := d.Expected
			if e <= 0 {
				e = float64(d.Avg)
			}
			sum += e * float64(count[mon.ID])
			ele = d.Element
		}
		return sum, ele
	}
	weapon := atk
	weapon.Element = ""
	base, cur := over(b, weapon)
	if atk.Element != "" {
		_, cur = over(b, atk)
	}
	var out []Converter
	same, best, bestExp := true, -1, base*1.0005
	for _, e := range converterElements {
		bb := b
		bb.Atk.States = maps.Clone(b.Atk.States)
		calc.SetAttackProperty(&bb, e)
		x := atk
		x.Element = e
		exp, _ := over(bb, x)
		if exp != base {
			same = false
		}
		if exp > bestExp {
			best, bestExp = len(out), exp
		}
		pct, n := 0, 0
		for _, mon := range mons {
			t, ok := c.AttrFix[mon.ElementLv][e][mon.Element]
			if !ok {
				t = 100
			}
			pct += t * count[mon.ID]
			n += count[mon.ID]
		}
		if n > 0 {
			pct = int(math.Round(float64(pct) / float64(n)))
		}
		out = append(out, Converter{Element: e, Label: tr(l, elementPT[e]), Pct: pct,
			Selected: cur == e, Forced: atk.Element == e})
	}
	if same {
		return nil
	}
	if best >= 0 {
		out[best].Best = true
	}
	return out
}

// Map sort orders.
const (
	MapSortUses   = "uses"
	MapSortDamage = "damage"
	MapSortCount  = "count"
	MapSortGain   = "gain" // SortMapRowsByGain
)

// SortMapRows orders the rows: fewest uses to kill first (then the most
// damage), the most damage first, or the most spawned first. Monsters
// without data go last.
func SortMapRows(rows []MapRow, by string) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.NoData != b.NoData {
			return b.NoData
		}
		switch by {
		case MapSortDamage:
			return a.Expected > b.Expected
		case MapSortCount:
			if a.Count != b.Count {
				return a.Count > b.Count
			}
			return a.Expected > b.Expected
		}
		au, bu := a.Uses, b.Uses
		if au == 0 {
			au = math.MaxInt
		}
		if bu == 0 {
			bu = math.MaxInt
		}
		if au != bu {
			return au < bu
		}
		return a.Expected > b.Expected
	})
}

// SortMapRowsByGain orders the rows by how much more damage the other map
// view (the equipment comparison's) does to each monster, the biggest
// gain first. Monsters without data go last.
func SortMapRowsByGain(rows []MapRow, other *MapView) {
	cmp := map[int]float64{}
	if other != nil {
		for _, r := range other.Rows {
			cmp[r.ID] = r.Expected
		}
	}
	gain := func(r MapRow) float64 {
		if r.Expected <= 0 {
			return math.Inf(-1)
		}
		return cmp[r.ID] / r.Expected
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.NoData != b.NoData {
			return b.NoData
		}
		return gain(a) > gain(b)
	})
}
