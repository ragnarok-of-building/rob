package clientimport

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"

	"ragnarok-of-building/internal/gamedata"
	"ragnarok-of-building/internal/rathena"
)

// Items of other servers the LATAM client does not have yet: the Good and
// Evil gear (crowns and boots, with the weapons of their sets and the
// enchants of their positions), and the Magistral shadow sets (S_DK_Armor...)
// with their classes' souls (DK_Soul_SW...: the 2nd position's enchants;
// latam-ro-calc's table gives every piece its enchants). Once the client
// lists one, its own name, texts and slots are used and nothing here
// applies to it.

var previewPrefixes = []string{"GoodnEvil_Circlet_", "FateSin_Boots_", "Justice_Vigor_", "Injustice_Vigor_", "Ch01_S_E_GAE"}

// magistralPieces are the Magistral shadow set's parts (S_<class>_<part>).
var magistralPieces = map[string]gamedata.Text{
	"Armor":   {"pt": "Malha Magistral", "es": "Malla Magistral"},
	"Shoes":   {"pt": "Greva Magistral", "es": "Grebas Magistrales"},
	"Earring": {"pt": "Brinco Magistral", "es": "Arete Magistral"},
	"Pendant": {"pt": "Colar Magistral", "es": "Collar Magistral"},
}

// magistral reports whether aegis is a Magistral piece or a class soul, and
// its class suffix (DK, IG...).
func magistral(aegis string) (class string, ok bool) {
	if rest, found := strings.CutPrefix(aegis, "S_"); found {
		if code, part, found := strings.Cut(rest, "_"); found && magistralPieces[part] != nil && previewClasses[code] != nil {
			return code, true
		}
	}
	if code, _, found := strings.Cut(aegis, "_Soul_"); found && previewClasses[code] != nil {
		return code, true
	}
	return "", false
}

// notGear are items whose AegisName starts like the gear's: boxes and hammers.
var notGear = []string{"_Box", "_Hammer"}

// previewClasses is each suffix's class (the code of its job), and the
// weapon the Night Watch crowns are for.
var previewClasses = map[string][]string{
	"DK": {"JT_DRAGON_KNIGHT"}, "IG": {"JT_IMPERIAL_GUARD"}, "AG": {"JT_ARCH_MAGE"}, "EM": {"JT_ELEMENTAL_MASTER"},
	"CD": {"JT_CARDINAL"}, "IQ": {"JT_INQUISITOR"}, "MT": {"JT_MEISTER"}, "BO": {"JT_BIOLO"},
	"SHC": {"JT_SHADOW_CROSS"}, "ABC": {"JT_ABYSS_CHASER"}, "WH": {"JT_WINDHAWK"},
	"TR": {"JT_TROUBADOUR", "JT_TROUVERE"}, "SS": {"JT_SHINKIRO", "JT_SHIRANUI"},
	"SKE": {"JT_SKY_EMPEROR"}, "SOA": {"JT_SOUL_ASCETIC"}, "HN": {"JT_HYPER_NOVICE"}, "SH": {"JT_SPIRIT_HANDLER"},
	"NW": {"JT_NIGHT_WATCH"}, "NW2": {"JT_NIGHT_WATCH"}, "NW3": {"JT_NIGHT_WATCH"}, "NW4": {"JT_NIGHT_WATCH"}, "NW5": {"JT_NIGHT_WATCH"},
}

var previewWeapons = map[string]gamedata.Text{
	"GoodnEvil_Circlet_NW":  {"pt": "Lança-Granadas", "es": "Lanzagranadas"},
	"GoodnEvil_Circlet_NW2": {"pt": "Revólver", "es": "Revólver"},
	"GoodnEvil_Circlet_NW3": {"pt": "Metralhadora", "es": "Ametralladora"},
	"GoodnEvil_Circlet_NW4": {"pt": "Espingarda", "es": "Escopeta"},
	"GoodnEvil_Circlet_NW5": {"pt": "Rifle", "es": "Rifle"},
}

// previewNames are the families' names, as in the client's own pieces
// (Coroa Ambivalente Imperial, Essência Infernal Arcana...).
var previewNames = map[string]gamedata.Text{
	"GoodnEvil_Circlet_": {"pt": "Coroa Ambivalente", "es": "Corona Ambivalente"},
	"FateSin_Boots_":     {"pt": "Bota Ambivalente", "es": "Botas Ambivalentes"},
	"Justice_Vigor_":     {"pt": "Essência Celestial", "es": "Esencia Celestial"},
	"Injustice_Vigor_":   {"pt": "Essência Infernal", "es": "Esencia Infernal"},
}

var previewTag = gamedata.Text{"pt": " (em breve)", "es": " (próximamente)", "en": " (soon)"}

// addPreviewItems puts in the catalog the preview items it lacks, for
// MergeRathena to fill in. It returns how many.
func addPreviewItems(c *gamedata.Catalog, db *rathena.DB) int {
	byID := map[int]string{}
	want := map[int]bool{}
	seed := map[int]bool{}
	for a, id := range db.Aegis {
		byID[id] = a
		for _, p := range previewPrefixes {
			if strings.HasPrefix(a, p) && !slices.ContainsFunc(notGear, func(s string) bool { return strings.HasSuffix(a, s) }) {
				want[id] = true
				seed[id] = seed[id] || p == "GoodnEvil_Circlet_"
			}
		}
		if _, ok := magistral(a); ok {
			want[id] = true
		}
	}
	// The weapons (and enchants) of the crowns' sets.
	for _, cb := range db.Combos {
		if slices.ContainsFunc(cb.Items, func(id int) bool { return seed[id] }) {
			for _, id := range cb.Items {
				want[id] = true
			}
		}
	}
	n := 0
	soulPic := soulPicture(c, db)
	for id := range want {
		ri := db.Items[id]
		if c.Items[id] != nil || ri == nil {
			continue
		}
		it := &gamedata.Item{ID: id, Preview: true, Slots: ri.Slots, Name: previewName(c, byID[id], ri.Name, ri.Script), Desc: soulDesc(c, ri.Script, ri.Name)}
		if strings.Contains(byID[id], "_Soul_") {
			it.Resource = soulPic // PreviewTexts puts latam-ro-calc's, where it has one
		}
		c.Items[id] = it
		n++
	}
	return n
}

// soulPicture is the picture of the class souls the client has (Alma de
// Golpe do Destino), for the souls it does not have yet.
func soulPicture(c *gamedata.Catalog, db *rathena.DB) string {
	best := ""
	for a, id := range db.Aegis {
		if _, ok := magistral(a); ok && strings.Contains(a, "_Soul_") {
			if it := c.Items[id]; it != nil && !it.Preview && it.Resource != "" && (best == "" || it.Resource < best) {
				best = it.Resource
			}
		}
	}
	return best
}

// masterName puts rAthena's "M. Night Watch Shadow Armor" in the client's
// English form (Master Imperial Guard Armor), so "master" finds it.
func masterName(en string) (string, bool) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(en), "M. ")
	if !ok {
		return en, false
	}
	for part := range magistralPieces {
		if strings.HasSuffix(rest, " Shadow "+part) {
			return "Master " + strings.TrimSuffix(rest, " Shadow "+part) + " " + part, true
		}
	}
	return en, false
}

func previewName(c *gamedata.Catalog, aegis, en, script string) gamedata.Text {
	name := gamedata.Text{"pt": en, "es": en, "en": en}
	classOf := func(suffix, l string) string {
		var of []string
		for _, code := range previewClasses[suffix] {
			for _, j := range c.Jobs {
				if j.Code == code {
					if s := j.Name[l]; s != "" {
						of = append(of, s)
					}
				}
			}
		}
		return strings.Join(of, "/")
	}
	for prefix, base := range previewNames {
		suffix, ok := strings.CutPrefix(aegis, prefix)
		if !ok || len(previewClasses[suffix]) == 0 {
			continue
		}
		for _, l := range []string{"pt", "es"} {
			s := base[l] + " (" + classOf(suffix, l)
			if w := previewWeapons[aegis][l]; w != "" {
				s += " - " + w
			}
			name[l] = s + ")"
		}
	}
	if code, ok := magistral(aegis); ok {
		_, part, _ := strings.Cut(strings.TrimPrefix(aegis, "S_"), "_")
		for _, l := range []string{"pt", "es"} {
			if base := magistralPieces[part]; base != nil {
				name[l] = base[l] + " (" + classOf(code, l) + ")"
			} else if ns := soulNames(c, script, en); len(ns) > 0 {
				name[l] = "Alma de " + ns[0][l] // as the client's (Alma de Golpe do Destino)
			}
		}
		if n, ok := masterName(en); ok {
			name["en"] = n
		}
	}
	if n, ok := strings.CutPrefix(aegis, "Ch01_S_E_GAE0"); ok {
		if n == "6" {
			name["pt"], name["es"] = "Cristal Dimensional (Bem e Mal)", "Cristal Dimensional (Bien y Mal)"
		} else {
			name["pt"], name["es"] = "Cristal da Fronteira (Bem e Mal) "+n, "Cristal de la Frontera (Bien y Mal) "+n
		}
	}
	for l, t := range previewTag {
		name[l] += t
	}
	return name
}

// soulNames are the names of the skills a soul's script raises, every one
// by 2 + refine/2 % (bonus2 bSkillAtk,"DK_STORMSLASH",2+(getrefine()/2)): the
// client's, found by the code or the code without _ATK (DK_SERVANTWEAPON_ATK),
// or for a skill the client lacks (SKE_SKY_SUN) the English one in the
// soul's rAthena name, "Sky Emperor Soul (Sky Sun)". Nil when a bonus is
// anything else or a name is not known.
func soulNames(c *gamedata.Catalog, script, en string) []gamedata.Text {
	// The codes, one per skill (ABC_ABYSS_FLAME and ABC_ABYSS_FLAME_ATK are one).
	var codes []string
	for _, p := range strings.Split(script, `bSkillAtk,"`)[1:] {
		code, val, _ := strings.Cut(p, `"`)
		val, _, _ = strings.Cut(val, ";")
		if val != ",2+(getrefine()/2)" && val != ",2+(.@r/2)" {
			return nil
		}
		if !slices.ContainsFunc(codes, func(x string) bool {
			return strings.TrimSuffix(x, "_ATK") == strings.TrimSuffix(code, "_ATK")
		}) {
			codes = append(codes, code)
		}
	}
	var out []gamedata.Text
	for _, code := range codes {
		var name gamedata.Text
		for _, try := range []string{code, strings.TrimSuffix(code, "_ATK")} {
			for _, sk := range c.Skills {
				if sk.Code == try && name == nil && sk.Name["pt"] != "" {
					name = sk.Name
				}
			}
		}
		if name == nil {
			_, in, ok := strings.Cut(en, "(")
			in, _, _ = strings.Cut(in, ")")
			if !ok || in == "" || len(codes) != 1 {
				return nil
			}
			name = gamedata.Text{"pt": in, "es": in, "en": in}
		}
		out = append(out, name)
	}
	return out
}

// soulDesc is a preview soul's text, as the client's souls read (Alma de
// Golpe do Destino); empty for other items.
func soulDesc(c *gamedata.Catalog, script, en string) gamedata.Lines {
	d := gamedata.Lines{}
	names := soulNames(c, script, en)
	if len(names) == 0 {
		return d
	}
	type text struct{ base, every, more string }
	texts := map[string]text{
		"pt": {"^0000FFDano de [%s] +2%%.^000000", "A cada 2 refinos:", "^0000FFDano de [%s] +1%% adicional.^000000"},
		"es": {"^0000FFDaño de [%s] +2%%.^000000", "Cada 2 refinos:", "^0000FFDaño de [%s] +1%%.^000000"},
		"en": {"^0000FF[%s] damage +2%%.^000000", "Every 2 refines:", "^0000FFAdditional [%s] damage +1%%.^000000"},
	}
	for l, t := range texts {
		var base, more []string
		for _, n := range names {
			s := n[l]
			if s == "" {
				s = n["en"]
			}
			base = append(base, fmt.Sprintf(t.base, s))
			more = append(more, fmt.Sprintf(t.more, s))
		}
		d[l] = append(append(base, t.every), more...)
	}
	return d
}

// PreviewTexts gives the preview items latam-ro-calc's English description,
// and leaves their bonuses to rAthena (there is no LATAM text to check the
// LATAM script against).
func PreviewTexts(c *gamedata.Catalog, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var items map[string]struct {
		ID          int    `json:"id"`
		Res         string `json:"resName"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(b, &items); err != nil {
		return err
	}
	notes := gamedata.Text{
		"pt": "Ainda não chegou ao LATAM: dados de outros servidores, que podem mudar aqui. Texto em inglês.",
		"es": "Aún no llegó a LATAM: datos de otros servidores, que pueden cambiar aquí. Texto en inglés.",
		"en": "Not in LATAM yet: data from other servers, which may change here.",
	}
	for _, x := range items {
		it := c.Items[x.ID]
		if it == nil || !it.Preview {
			continue
		}
		it.Resource = x.Res
		it.Latam, it.LatamProcs = nil, nil
		if strings.ContainsFunc(x.Description, func(r rune) bool { return unicode.IsLetter(r) && r > 0x24F }) {
			continue // not English (the souls' are Thai): the text written here, if any (soulDesc)
		}
		lines := strings.Split(strings.TrimSpace(x.Description), "\n")
		for i, s := range lines {
			if n, ok := masterName(s); ok { // the set lists name the pieces as the items do
				lines[i] = n
			}
		}
		for l, n := range notes {
			it.Desc[l] = append([]string{n, "--------------------------"}, lines...)
		}
	}
	for _, it := range c.Items {
		if !it.Preview {
			continue
		}
		for l, n := range notes {
			switch d := it.Desc[l]; {
			case len(d) == 0:
				it.Desc[l] = []string{n}
			case !strings.HasPrefix(d[0], notes[l][:20]): // a text written here (soulDesc)
				short, _, _ := strings.Cut(n, " Text")
				it.Desc[l] = append([]string{short, "--------------------------"}, d...)
			}
		}
	}
	return nil
}
