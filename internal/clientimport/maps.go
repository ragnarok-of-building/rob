package clientimport

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"ragnarok-of-building/internal/gamedata"
	"ragnarok-of-building/internal/grf"
	"ragnarok-of-building/internal/lua51"
)

// ImportMaps reads which monsters spawn on each map, and how many, from the
// client's navigation list (the one /navi uses): data.grf's
// navi_mob_br.lub, whose Navi_Mob entries are {map, npc id, 300 (or 301
// for a boss), monster ID | count << 16, name, AegisName, level, ...}. The
// map names come from System/mapInfo_<lang>.lub (mapTbl_string), else
// the grf's mapnametable.txt, else the navigation's map list; a map with
// none keeps its code. The navigation's links give the entrances
// (Catalog.MapGates). It returns how many maps it read.
func ImportMaps(dir string, c *gamedata.Catalog) (int, error) {
	a, err := grf.Open(filepath.Join(dir, "data.grf"))
	if err != nil {
		return 0, err
	}
	defer a.Close()
	b, err := a.Read(`data\` + luaDir + `navigation\navi_mob_br.lub`)
	if err != nil {
		return 0, err
	}
	g, err := lua51.Load(b)
	if err != nil {
		var pe *lua51.PartialError
		if !errors.As(err, &pe) {
			return 0, fmt.Errorf("navi_mob_br.lub: %w", err)
		}
	}
	list, ok := g["Navi_Mob"].(*lua51.Table)
	if !ok {
		return 0, errors.New("navi_mob_br.lub: no Navi_Mob table")
	}
	byCode := map[string]*gamedata.Map{}
	for _, e := range list.Array() {
		row := tab(e)
		if row == nil {
			continue
		}
		f := row.Array()
		if len(f) < 4 {
			continue
		}
		code := strings.ToLower(str(f[0]))
		kind := num(f[2])
		packed := num(f[3])
		id, count := packed&0xffff, packed>>16
		if code == "" || code == "null" || id == 0 || count == 0 || kind != 300 && kind != 301 {
			continue
		}
		m := byCode[code]
		if m == nil {
			m = &gamedata.Map{Code: code}
			byCode[code] = m
		}
		merged := false
		for i := range m.Mobs {
			if m.Mobs[i].ID == id { // listed twice: one spawn line each
				m.Mobs[i].Count += count
				m.Mobs[i].Boss = m.Mobs[i].Boss || kind == 301
				merged = true
			}
		}
		if !merged {
			m.Mobs = append(m.Mobs, gamedata.MapMob{ID: id, Count: count, Boss: kind == 301})
		}
	}
	names := mapNames(dir, a)
	naviNames(a, names)
	c.MapGates = mapGates(a, byCode, names)
	c.Maps = c.Maps[:0]
	for code, m := range byCode {
		m.Name = names[code]
		sort.SliceStable(m.Mobs, func(i, j int) bool {
			if m.Mobs[i].Count != m.Mobs[j].Count {
				return m.Mobs[i].Count > m.Mobs[j].Count
			}
			return m.Mobs[i].ID < m.Mobs[j].ID
		})
		c.Maps = append(c.Maps, m)
	}
	sort.Slice(c.Maps, func(i, j int) bool { return c.Maps[i].Code < c.Maps[j].Code })
	return len(c.Maps), nil
}

// mapGates reads the client's navigation links (navi_link_br.lub: {map,
// npc id, 200, 99999, "", warp name, x, y, destination, x, y}) and keeps
// the maps without monsters that warp straight to maps with monsters:
// the entrances the map search looks through. Missing links leave none.
func mapGates(a *grf.Archive, mobs map[string]*gamedata.Map, names map[string]gamedata.Text) []*gamedata.MapGate {
	b, err := a.Read(`data\` + luaDir + `navigation\navi_link_br.lub`)
	if err != nil {
		return nil
	}
	g, err := lua51.Load(b)
	if err != nil {
		var pe *lua51.PartialError
		if !errors.As(err, &pe) {
			return nil
		}
	}
	list, ok := g["Navi_Link"].(*lua51.Table)
	if !ok {
		return nil
	}
	byCode := map[string]*gamedata.MapGate{}
	for _, e := range list.Array() {
		row := tab(e)
		if row == nil {
			continue
		}
		f := row.Array()
		if len(f) < 9 {
			continue
		}
		from, to := strings.ToLower(str(f[0])), strings.ToLower(str(f[8]))
		if from == "" || from == to || mobs[from] != nil || mobs[to] == nil {
			continue
		}
		gate := byCode[from]
		if gate == nil {
			gate = &gamedata.MapGate{Code: from, Name: names[from]}
			byCode[from] = gate
		}
		if !slices.Contains(gate.To, to) {
			gate.To = append(gate.To, to)
		}
	}
	out := make([]*gamedata.MapGate, 0, len(byCode))
	for _, gate := range byCode {
		slices.Sort(gate.To)
		out = append(out, gate)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// naviNames adds the navigation list's names (navi_map_br.lub: {map,
// name, ...}, Portuguese) for the maps nothing else names, such as
// Varmundt's mansion.
func naviNames(a *grf.Archive, names map[string]gamedata.Text) {
	b, err := a.Read(`data\` + luaDir + `navigation\navi_map_br.lub`)
	if err != nil {
		return
	}
	g, err := lua51.Load(b)
	if err != nil {
		var pe *lua51.PartialError
		if !errors.As(err, &pe) {
			return
		}
	}
	list, ok := g["Navi_Map"].(*lua51.Table)
	if !ok {
		return
	}
	for _, e := range list.Array() {
		row := tab(e)
		if row == nil {
			continue
		}
		f := row.Array()
		if len(f) < 2 {
			continue
		}
		code, name := strings.ToLower(str(f[0])), strings.TrimSpace(str(f[1]))
		if code == "" || name == "" || names[code].Get("pt") != "" {
			continue
		}
		if names[code] == nil {
			names[code] = gamedata.Text{}
		}
		names[code]["pt"] = name
	}
}

// mapNames reads every map's name in the catalog languages: mapInfo first,
// then mapnametable.txt for the maps it leaves out.
func mapNames(dir string, a *grf.Archive) map[string]gamedata.Text {
	out := map[string]gamedata.Text{}
	set := func(code, lang, name string) {
		code = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(code), ".rsw"))
		name = strings.TrimSpace(name)
		if code == "" || name == "" {
			return
		}
		if out[code] == nil {
			out[code] = gamedata.Text{}
		}
		if out[code][lang] == "" {
			out[code][lang] = name
		}
	}
	files := map[string]string{"pt": "mapInfo_ptBR.lub", "en": "mapInfo_enUS.lub", "es": "mapInfo_esES.lub"}
	for _, l := range langDirs {
		b, err := os.ReadFile(filepath.Join(dir, "System", files[l.lang]))
		if err != nil {
			continue
		}
		g, err := lua51.Load(b)
		if err != nil {
			var pe *lua51.PartialError
			if !errors.As(err, &pe) {
				continue
			}
		}
		tbl, ok := g["mapTbl_string"].(*lua51.Table)
		if !ok {
			continue
		}
		for k, v := range tbl.Hash {
			if row := tab(v); row != nil {
				set(str(k), l.lang, str(row.Get("displayName")))
			}
		}
	}
	for _, l := range langDirs {
		b, err := a.Read(`data\` + l.grfDir + `mapnametable.txt`)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(str(string(b)), "\n") {
			if strings.HasPrefix(line, "//") {
				continue
			}
			p := strings.Split(line, "#")
			if len(p) >= 2 {
				set(p[0], l.lang, p[1])
			}
		}
	}
	return out
}
