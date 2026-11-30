package clientimport

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"ragnarok-of-building/internal/gamedata"
)

// wikiOptTable is one combiner table of bROWiki's "Bônus Aleatórios" page,
// as tools/browiki/randomopts.py writes it: the items it works on and, per
// position, the options it rolls ("FOR +1~5.") with their ranges.
type wikiOptTable struct {
	Combiner  string `json:"combiner"`
	Items     []int  `json:"items"`
	Positions [][]struct {
		Text     string `json:"text"`
		Min, Max int
	} `json:"positions"`
}

// WikiItemOpts gives the items of bROWiki's combiner tables (LATAM's own
// lists, over rAthena's and latam-ro-calc's count) their random options
// per position, with the wiki's ranges; an item in several tables (the
// Selo de Loki's four coins) takes every option of each position. It
// returns how many items it set and the option texts it could not match.
func WikiItemOpts(c *gamedata.Catalog, path string) (int, []string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, nil, err
	}
	var tables []wikiOptTable
	if err := json.Unmarshal(b, &tables); err != nil {
		return 0, nil, err
	}
	m := newOptMatcher(c)
	merged := map[int][][]gamedata.OptRange{}
	var unmatched []string
	for _, t := range tables {
		var pos [][]gamedata.OptRange
		for _, rolls := range t.Positions {
			var p []gamedata.OptRange
			for _, r := range rolls {
				ids := m.match(r.Text)
				if len(ids) == 0 {
					if !slices.Contains(unmatched, r.Text) {
						unmatched = append(unmatched, r.Text)
					}
					continue
				}
				lo, hi := r.Min, r.Max
				if hi == 0 { // an option with no value (an element, indestructible)
					lo, hi = 1, 1
				}
				for _, id := range ids {
					p = mergeRange(p, gamedata.OptRange{ID: id, Min: lo, Max: hi})
				}
			}
			pos = append(pos, p)
		}
		for _, id := range t.Items {
			it := c.Items[id]
			if it == nil || (it.Type != "Weapon" && it.Type != "Armor" && it.Type != "ShadowGear") {
				continue
			}
			cur := merged[id]
			for i, p := range pos {
				for len(cur) <= i {
					cur = append(cur, nil)
				}
				for _, r := range p {
					cur[i] = mergeRange(cur[i], r)
				}
			}
			merged[id] = cur
		}
	}
	n := 0
	for id, pos := range merged {
		if len(pos) == 0 || slices.ContainsFunc(pos, func(p []gamedata.OptRange) bool { return len(p) == 0 }) {
			continue
		}
		for i := range pos {
			slices.SortFunc(pos[i], func(a, b gamedata.OptRange) int { return a.ID - b.ID })
		}
		if c.ItemOpts == nil {
			c.ItemOpts = map[int]*gamedata.ItemOpts{}
		}
		c.ItemOpts[id] = &gamedata.ItemOpts{Positions: pos}
		n++
	}
	return n, unmatched, nil
}

// mergeRange adds r to the list, widening the range of an option already
// there.
func mergeRange(list []gamedata.OptRange, r gamedata.OptRange) []gamedata.OptRange {
	if k := slices.IndexFunc(list, func(o gamedata.OptRange) bool { return o.ID == r.ID }); k >= 0 {
		list[k].Min = min(list[k].Min, r.Min)
		list[k].Max = max(list[k].Max, r.Max)
		return list
	}
	return append(list, r)
}

// optMatcher finds the client's random options for the wiki's texts.
type optMatcher struct {
	byName map[string][]int // normalized name -> option IDs
	vars   map[string]int   // Var (BODY_ATTR_FIRE...) -> option ID
}

func newOptMatcher(c *gamedata.Catalog) *optMatcher {
	m := &optMatcher{byName: map[string][]int{}, vars: map[string]int{}}
	for id, o := range c.RandomOpts {
		m.vars[o.Var] = id
		if n := normOpt(o.Name.Get("pt")); n != "" {
			m.byName[n] = append(m.byName[n], id)
		}
	}
	for k := range m.byName {
		slices.Sort(m.byName[k])
	}
	return m
}

// The wiki's placeholders and what they stand for.
var (
	wikiElements = []string{"Neutro", "Água", "Terra", "Fogo", "Vento", "Veneno", "Sagrado", "Sombrio", "Fantasma", "Maldito"}
	eleVar       = []string{"NOTHING", "WATER", "GROUND", "FIRE", "WIND", "POISON", "SAINT", "DARKNESS", "TELEKINESIS", "UNDEAD"}
	placeholders = map[string][]string{
		"[prop.]":       wikiElements,
		"[propriedade]": wikiElements,
		"[raça]":        {"Amorfo", "Morto-Vivo", "Bruto", "Planta", "Inseto", "Peixe", "Demônio", "Humanoide", "Anjo", "Dragão"},
		"[tamanho]":     {"Pequeno", "Médio", "Grande"},
		"[atributo]":    {"FOR", "AGI", "VIT", "INT", "DES", "SOR"},
	}
	cellSpan = regexp.MustCompile(`^\s*rowspan=\d+\s*\|\s*`)
)

// match is the options a text stands for: several for a placeholder
// ("[RAÇA]"), none when unknown.
func (m *optMatcher) match(text string) []int {
	text = cellSpan.ReplaceAllString(text, "")
	low := strings.ToLower(text)
	for ph, words := range placeholders {
		if strings.Contains(low, ph) {
			var out []int
			for _, w := range words {
				out = append(out, m.match(strings.Replace(low, ph, w, 1))...)
			}
			return out
		}
	}
	n := normOpt(text)
	// The armor's element and the indestructible gear name their Var.
	if rest, ok := strings.CutPrefix(n, "armadura propriedade "); ok {
		for i, e := range wikiElements {
			if rest == normOpt(e) {
				if id, ok := m.vars["BODY_ATTR_"+eleVar[i]]; ok {
					return []int{id}
				}
			}
		}
	}
	switch n {
	case "armadura indestrutivel em batalha":
		return m.byVar("BODY_INDESTRUCTIBLE")
	case "arma indestrutivel em batalha":
		return m.byVar("WEAPON_INDESTRUCTIBLE")
	}
	for _, a := range optAliases {
		n = a.re.ReplaceAllString(n, a.to)
	}
	return m.byName[n]
}

func (m *optMatcher) byVar(v string) []int {
	if id, ok := m.vars[v]; ok {
		return []int{id}
	}
	return nil
}

// optAliases turn the wiki's wording into the client's (both normalized).
var optAliases = []struct {
	re *regexp.Regexp
	to string
}{
	{regexp.MustCompile(`^cri #$`), "crit #"},
	{regexp.MustCompile(`^(custo|consumo) sp #%$`), "custo sp das habilidades #%"},
	{regexp.MustCompile(`^exp ao derrotar #%$`), "exp todas as racas #%"},
	{regexp.MustCompile(`^resistencia propriedade (\S+) #%$`), "resistencia $1 #%"},
	{regexp.MustCompile(`^resistencia todas as propriedades exceto neutro #%$`), "resist. elemental (menos neutro) #%"},
	{regexp.MustCompile(`^dano magico (neutro|agua|terra|fogo|vento|veneno|sagrado|sombrio|fantasma|maldito) #%$`), "dano magico propriedade $1 #%"},
	{regexp.MustCompile(`^anula penalidade tamanho$`), "anula penalidade tamanho arma"},
}

var (
	optNum    = regexp.MustCompile(`\d[\d.]*(\s*~\s*\d[\d.]*)?`)
	optSign   = regexp.MustCompile(`[+-]\s*#`)
	optFiller = map[string]bool{"de": true, "da": true, "do": true, "a": true, "alvo": true, "raca": true,
		"monstros": true, "oponentes": true, "pela": true, "adquirida": true}
	accents = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
)

// normOpt is an option's text without case, accents, values, signs and
// filler words: "Dano físico contra alvo de Água +%d%%" and "Dano físico
// contra oponentes Água +1~7%." both read "dano fisico contra agua #%".
func normOpt(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s, _, _ = transform.String(accents, s)
	s = strings.NewReplacer("%d%%", "#%", "%d", "#", "%%", "%").Replace(s)
	s = optNum.ReplaceAllString(s, "#")
	s = optSign.ReplaceAllString(s, "#")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimRight(s, ". ")
	var out []string
	for _, w := range strings.Fields(s) {
		if !optFiller[w] {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}
