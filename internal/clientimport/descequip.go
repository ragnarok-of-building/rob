package clientimport

import (
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"ragnarok-of-building/internal/gamedata"
)

// descKind maps the description's "Tipo:" (PT client) to rAthena's type,
// subtype and equip locations.
var descKind = map[string]struct {
	typ, sub string
	locs     []string
}{
	"capa":                 {"Armor", "", []string{"Garment"}},
	"calçado":              {"Armor", "", []string{"Shoes"}},
	"armadura":             {"Armor", "", []string{"Armor"}},
	"roupa":                {"Armor", "", []string{"Armor"}},
	"escudo":               {"Armor", "", []string{"Left_Hand"}},
	"acessório":            {"Armor", "", []string{"Both_Accessory"}},
	"aces. esquerdo":       {"Armor", "", []string{"Left_Accessory"}},
	"aces. direito":        {"Armor", "", []string{"Right_Accessory"}},
	"equip. para cabeça":   {"Armor", "", nil}, // position from "Equipa em:"
	"adaga":                {"Weapon", "Dagger", []string{"Right_Hand"}},
	"espada":               {"Weapon", "1hSword", []string{"Right_Hand"}},
	"espada de duas mãos":  {"Weapon", "2hSword", []string{"Both_Hand"}},
	"lança":                {"Weapon", "1hSpear", []string{"Right_Hand"}},
	"lança de duas mãos":   {"Weapon", "2hSpear", []string{"Both_Hand"}},
	"machado":              {"Weapon", "1hAxe", []string{"Right_Hand"}},
	"machado de duas mãos": {"Weapon", "2hAxe", []string{"Both_Hand"}},
	"maça":                 {"Weapon", "Mace", []string{"Right_Hand"}},
	"cajado":               {"Weapon", "Staff", []string{"Right_Hand"}},
	"cajado de duas mãos":  {"Weapon", "2hStaff", []string{"Both_Hand"}},
	"arco":                 {"Weapon", "Bow", []string{"Both_Hand"}},
	"soqueira":             {"Weapon", "Knuckle", []string{"Right_Hand"}},
	"instrumento musical":  {"Weapon", "Musical", []string{"Right_Hand"}},
	"chicote":              {"Weapon", "Whip", []string{"Right_Hand"}},
	"livro":                {"Weapon", "Book", []string{"Right_Hand"}},
	"katar":                {"Weapon", "Katar", []string{"Both_Hand"}},
	"shuriken huuma":       {"Weapon", "Huuma", []string{"Both_Hand"}},
	"pistola":              {"Weapon", "Revolver", []string{"Both_Hand"}},
	"rifle":                {"Weapon", "Rifle", []string{"Both_Hand"}},
	"espingarda":           {"Weapon", "Shotgun", []string{"Both_Hand"}},
	"metralhadora":         {"Weapon", "Gatling", []string{"Both_Hand"}},
	"lança-granadas":       {"Weapon", "Grenade", []string{"Both_Hand"}},
}

var headPos = map[string]string{"topo": "Head_Top", "top": "Head_Top", "meio": "Head_Mid", "mid": "Head_Mid",
	"middle": "Head_Mid", "baixo": "Head_Low", "lower": "Head_Low", "low": "Head_Low"}

var (
	descColor = regexp.MustCompile(`\^[0-9a-fA-F]{6}`)
	descNum   = func(label string) *regexp.Regexp {
		return regexp.MustCompile(`(?i)(?:^|\s)` + label + `:\s*(\d+)`)
	}
	reDescATK    = descNum(`ATQ`)
	reDescMATK   = descNum(`ATQM`)
	reDescDEF    = descNum(`DEF`)
	reDescWLv    = descNum(`Nível da arma`)
	reDescEquip  = descNum(`Nível necessário`)
	reDescWeight = descNum(`Peso`)
)

// DescEquip gives the LATAM-only equipment rAthena doesn't have (no type, so
// no slot rules) its type, slot, ATK/DEF, weapon and required level from the
// client description ("Tipo: Capa", "Equipa em: Topo", "DEF: 40", ...), so
// the equipment picker can offer it. Boxes are skipped: their text describes
// what they hold.
func DescEquip(c *gamedata.Catalog) int {
	n := 0
	for _, it := range c.Items {
		if it.Type != "" || isBox(it) {
			continue
		}
		var lines []string
		for _, l := range it.Desc["pt"] {
			lines = append(lines, strings.TrimSpace(descColor.ReplaceAllString(l, "")))
		}
		kind, pos := "", ""
		for _, l := range lines {
			if v, ok := strings.CutPrefix(l, "Tipo:"); ok && kind == "" {
				v = strings.TrimSpace(v)
				if i := strings.Index(v, " Defense"); i >= 0 { // "Equip. para Cabeça Defense: 0"
					v = v[:i]
				}
				kind = strings.ToLower(v)
			}
			if v, ok := strings.CutPrefix(l, "Equipa em:"); ok && pos == "" {
				pos = strings.ToLower(strings.TrimSpace(v))
			}
		}
		// Cards and visuals: the position from "Equipa em:".
		if kind == "carta" || kind == "visual" {
			if locs := descPositions(pos, kind == "visual"); len(locs) > 0 {
				it.Locations = locs
				if kind == "carta" {
					it.Type = "Card"
				} else {
					it.Type = "Armor"
				}
				n++
			}
			continue
		}
		k, ok := descKind[kind]
		if !ok {
			continue
		}
		locs := k.locs
		if locs == nil { // headgear
			for word, loc := range headPos {
				if strings.Contains(pos, word) {
					locs = appendUnique(locs, loc)
				}
			}
			if len(locs) == 0 {
				locs = []string{"Head_Top"}
			}
		}
		it.Type, it.SubType, it.Locations = k.typ, k.sub, locs
		it.Refineable = true
		set := false
		for _, l := range lines {
			switch {
			case strings.HasPrefix(l, "---"):
				set = false
			case strings.HasPrefix(l, "Conjunto"):
				set = true
			case !set && reGrade.MatchString(l): // "Grau D ou mais:"
				it.Gradable = true
			}
			num := func(re *regexp.Regexp) int {
				if m := re.FindStringSubmatch(l); m != nil {
					v, _ := strconv.Atoi(m[1])
					return v
				}
				return -1
			}
			if v := num(reDescATK); v >= 0 && it.Attack == 0 {
				it.Attack = v
			}
			if v := num(reDescMATK); v >= 0 && it.MagicAttack == 0 {
				it.MagicAttack = v
			}
			if v := num(reDescDEF); v >= 0 && it.Defense == 0 {
				it.Defense = v
			}
			if v := num(reDescWLv); v > 0 {
				it.WeaponLv = v
			}
			if v := num(reDescEquip); v > 0 {
				it.EquipLvMin = v
			}
			if v := num(reDescWeight); v >= 0 && it.Weight == 0 {
				it.Weight = v
			}
		}
		if it.Type == "Armor" && it.ArmorLv == 0 {
			it.ArmorLv = 1
		}
		it.DescEquip = true
		n++
	}
	descClasses(c)
	return n
}

// descClasses gives the gear DescEquip typed the class limit its "Classes:"
// line states ("Cardeais e evoluções"): the one most of rAthena's items with
// the same line have (the wider one on a tie). A line no other item has, or
// one for everyone, sets no limit.
func descClasses(c *gamedata.Catalog) {
	line := func(it *gamedata.Item) string {
		for _, l := range it.Desc["pt"] {
			l = strings.ToLower(strings.TrimSpace(descColor.ReplaceAllString(l, "")))
			if v, ok := strings.CutPrefix(l, "classes:"); ok {
				v = strings.TrimSpace(v)
				if v == "arcebispo e evoluções" { // so written on Báculo Dínamo
					v = "arcebispos e evoluções"
				}
				return v
			}
		}
		return ""
	}
	type limit struct {
		jobs, classes []string
		n             int
	}
	known := map[string]map[string]*limit{}
	for _, it := range c.Items {
		if it.DescEquip || it.Type != "Weapon" && it.Type != "Armor" || len(it.EquipJobs) == 0 {
			continue
		}
		l := line(it)
		if l == "" || strings.HasPrefix(l, "todas") {
			continue
		}
		jobs, classes := slices.Sorted(slices.Values(it.EquipJobs)), slices.Sorted(slices.Values(it.EquipClasses))
		k := strings.Join(jobs, " ") + "/" + strings.Join(classes, " ")
		if known[l] == nil {
			known[l] = map[string]*limit{}
		}
		if known[l][k] == nil {
			known[l][k] = &limit{jobs: jobs, classes: classes}
		}
		known[l][k].n++
	}
	for _, it := range c.Items {
		if !it.DescEquip {
			continue
		}
		var best *limit
		bestKey := ""
		for k, l := range known[line(it)] {
			// Shorter key on a tie: no class tier asked for.
			if best == nil || l.n > best.n || l.n == best.n && (len(k) < len(bestKey) || len(k) == len(bestKey) && k < bestKey) {
				best, bestKey = l, k
			}
		}
		if best != nil {
			it.EquipJobs, it.EquipClasses = best.jobs, best.classes
		}
	}
}

func isBox(it *gamedata.Item) bool {
	name := strings.ToLower(it.Name.Get("pt"))
	en := strings.ToLower(it.Name.Get("en"))
	return strings.HasPrefix(name, "caixa") || strings.HasPrefix(name, "pacote") || strings.Contains(en, " box") || strings.HasSuffix(en, "box")
}

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

var (
	reDescReqLv    = regexp.MustCompile(`(?i)^N[ií]vel (?:necess[aá]rio|m[ií]nimo)\s*:\s*(\d+)`)
	reDescWeaponLv = regexp.MustCompile(`(?i)^N[ií]vel da arma\s*:\s*(\d+)`)
	reDescArmorLv  = regexp.MustCompile(`(?i)^N[ií]vel do equip(?:amento|\.)?\s*:\s*(\d+)`)
)

// DescLevels takes the required base level, the weapon level and the armor
// level from the LATAM client's description where it gives them: rAthena's
// are kRO's and differ on hundreds of items (Jaqueta de Motociclista needs
// level 55 in LATAM, not 1). Returns how many items changed.
func DescLevels(c *gamedata.Catalog) int {
	n := 0
	for _, it := range c.Items {
		if it.Type != "Weapon" && it.Type != "Armor" && it.Type != "ShadowGear" {
			continue
		}
		changed := false
		for _, l := range it.Desc["pt"] {
			l = strings.TrimSpace(descColor.ReplaceAllString(l, ""))
			num := func(re *regexp.Regexp) int {
				if m := re.FindStringSubmatch(l); m != nil {
					v, _ := strconv.Atoi(m[1])
					return v
				}
				return 0
			}
			if v := num(reDescReqLv); v > 0 && v != it.EquipLvMin {
				it.EquipLvMin, changed = v, true
			}
			if v := num(reDescWeaponLv); v > 0 && it.Type == "Weapon" && v != it.WeaponLv {
				it.WeaponLv, changed = v, true
			}
			if v := num(reDescArmorLv); v > 0 && it.Type == "Armor" && v != it.ArmorLv {
				it.ArmorLv, changed = v, true
			}
		}
		if changed {
			n++
		}
	}
	return n
}

// descPositions reads "Equipa em:" for a card or a visual ("Capa", "Topo,
// Meio e Baixo", "Armadura", "Acessório"...).
func descPositions(pos string, costume bool) []string {
	var locs []string
	add := func(l string) { locs = appendUnique(locs, l) }
	for word, loc := range headPos {
		if strings.Contains(pos, word) {
			if costume {
				loc = "Costume_" + loc
			}
			add(loc)
		}
	}
	switch {
	case strings.Contains(pos, "capa"):
		if costume {
			add("Costume_Garment")
		} else {
			add("Garment")
		}
	case costume:
	case strings.Contains(pos, "armadura"):
		add("Armor")
	case strings.Contains(pos, "calçado") || strings.Contains(pos, "sapato"):
		add("Shoes")
	case strings.Contains(pos, "escudo"):
		add("Left_Hand")
	case strings.Contains(pos, "acessório"):
		add("Both_Accessory")
	case strings.Contains(pos, "arma"):
		add("Right_Hand")
	case strings.Contains(pos, "cabeça"):
		add("Head_Top")
		add("Head_Mid")
		add("Head_Low")
	}
	sort.Strings(locs)
	return locs
}
