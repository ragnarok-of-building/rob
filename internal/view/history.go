package view

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// ChangeText says in a few words what changed from build a to build b: a
// line of the undo history (Alt+V).
func (v *Views) ChangeText(a, b calc.Build, l string) string {
	return changeText(v.s.opt.Catalog, a, b, l)
}

// changeText lists the changes, the first two in full and how many more.
func changeText(c *gamedata.Catalog, a, b calc.Build, l string) string {
	h := changeNames{c: c, l: l}
	var parts []string
	add := func(s string) { parts = append(parts, s) }
	if a.Job != b.Job {
		add(fmt.Sprintf("%s: %s", tr(l, "Classe"), h.job(b.Job)))
	}
	if a.Phase != b.Phase {
		add(tr(l, "Servidor trocado"))
	}
	if a.BaseLv != b.BaseLv {
		add(fmt.Sprintf("%s %d → %d", tr(l, "Base Lv."), a.BaseLv, b.BaseLv))
	}
	if a.JobLv != b.JobLv {
		add(fmt.Sprintf("%s %d → %d", tr(l, "Classe Lv."), a.JobLv, b.JobLv))
	}
	if s := statsChange(l, "Atributos", statNames, a.Stats, b.Stats); s != "" {
		add(s)
	}
	if s := statsChange(l, "Traços", traitNames, a.Traits, b.Traits); s != "" {
		add(s)
	}
	for _, slot := range calc.Slots {
		if s := h.slot(slot, a.Equip[slot], b.Equip[slot]); s != "" {
			add(s)
		}
	}
	if s := h.skills(a.Skills, b.Skills); s != "" {
		add(s)
	}
	if s := h.buffs(a, b); s != "" {
		add(s)
	}
	if a.Pet != b.Pet {
		add(fmt.Sprintf("%s: %s", tr(l, "Pet"), h.item(b.Pet)))
	} else if a.PetIntimacy != b.PetIntimacy {
		add(tr(l, "Intimidade do pet"))
	}
	if a.Target != b.Target {
		add(fmt.Sprintf("%s: %s", tr(l, "Alvo"), monsterName(c, strconv.Itoa(b.Target), l)))
	}
	if s := h.attack(a.Atk, b.Atk); s != "" {
		add(s)
	}
	if !maps.EqualFunc(a.Landed, b.Landed, slices.Equal[[]int]) {
		add(tr(l, "Acertos da habilidade"))
	}
	if !slices.Equal(a.Cycle, b.Cycle) {
		add(tr(l, "Ciclo de habilidades"))
	}
	switch len(parts) {
	case 0:
		return tr(l, "Mudança no build")
	case 1, 2:
		return strings.Join(parts, " · ")
	}
	return fmt.Sprintf(tr(l, "%s · %s e mais %d"), parts[0], parts[1], len(parts)-2)
}

// statsChange: "FOR 120 → 121" for one stat, "Atributos: FOR +5, DES +3"
// for several.
func statsChange(l, title string, names [6]string, a, b [6]int) string {
	var one string
	var diffs []string
	for i := range a {
		if a[i] != b[i] {
			one = fmt.Sprintf("%s %d → %d", tr(l, names[i]), a[i], b[i])
			diffs = append(diffs, fmt.Sprintf("%s %+d", tr(l, names[i]), b[i]-a[i]))
		}
	}
	switch len(diffs) {
	case 0:
		return ""
	case 1:
		return one
	}
	return tr(l, title) + ": " + strings.Join(diffs, ", ")
}

type changeNames struct {
	c *gamedata.Catalog
	l string
}

func (h changeNames) job(id int) string {
	if j := h.c.Jobs[id]; j != nil {
		return j.Name.Get(h.l)
	}
	return strconv.Itoa(id)
}

func (h changeNames) item(id int) string {
	if id == 0 {
		return tr(h.l, "nenhum")
	}
	return itemName(h.c, strconv.Itoa(id), h.l)
}

func (h changeNames) skill(id int) string {
	if id == 0 {
		return tr(h.l, "Ataque básico")
	}
	return skillName(h.c, strconv.Itoa(id), h.l)
}

// slot: what changed in one equipment slot.
func (h changeNames) slot(key string, a, b calc.Equip) string {
	name := tr(h.l, slotLabel(key))
	switch {
	case a.Item != b.Item && b.Item == 0:
		return fmt.Sprintf(tr(h.l, "%s: removido"), name)
	case a.Item != b.Item:
		it := h.item(b.Item)
		if b.Refine > 0 {
			it = fmt.Sprintf("+%d %s", b.Refine, it)
		}
		return name + ": " + it
	case a.Refine != b.Refine:
		return fmt.Sprintf(tr(h.l, "%s: refino +%d → +%d"), name, a.Refine, b.Refine)
	case a.Grade != b.Grade:
		return fmt.Sprintf(tr(h.l, "%s: grau"), name)
	case a.Cards != b.Cards:
		for i := range b.Cards {
			if b.Cards[i] != a.Cards[i] && b.Cards[i] != 0 {
				return name + ": " + h.item(b.Cards[i])
			}
		}
		return fmt.Sprintf(tr(h.l, "%s: carta removida"), name)
	case !slices.Equal(a.Opts, b.Opts):
		return fmt.Sprintf(tr(h.l, "%s: opções aleatórias"), name)
	}
	return ""
}

// skills: "Lâmina Atroz nv. 5" for one skill, "Habilidades (3)" for more.
func (h changeNames) skills(a, b map[int]int) string {
	var ids []int
	for _, id := range slices.Sorted(maps.Keys(mergeKeys(a, b))) {
		if a[id] != b[id] {
			ids = append(ids, id)
		}
	}
	switch len(ids) {
	case 0:
		return ""
	case 1:
		return fmt.Sprintf(tr(h.l, "%s nv. %d"), h.skill(ids[0]), b[ids[0]])
	}
	return fmt.Sprintf(tr(h.l, "Habilidades (%d)"), len(ids))
}

// buffs: the party buffs, consumables, item effects and class states.
func (h changeNames) buffs(a, b calc.Build) string {
	type change struct {
		key    string
		before int
		after  int
	}
	var ch []change
	for _, m := range [][2]map[string]int{{a.Buffs, b.Buffs}, {a.Atk.States, b.Atk.States}} {
		for _, k := range slices.Sorted(maps.Keys(mergeKeys(m[0], m[1]))) {
			if m[0][k] != m[1][k] {
				ch = append(ch, change{k, m[0][k], m[1][k]})
			}
		}
	}
	switch len(ch) {
	case 0:
		return ""
	case 1:
		name := h.buffName(ch[0].key, b)
		if name == "" {
			name = h.buffName(ch[0].key, a)
		}
		switch {
		case ch[0].after == 0:
			return fmt.Sprintf(tr(h.l, "%s desligado"), name)
		case ch[0].before == 0:
			return fmt.Sprintf(tr(h.l, "%s ligado"), name)
		}
		return fmt.Sprintf("%s: %d → %d", name, ch[0].before, ch[0].after)
	}
	return fmt.Sprintf(tr(h.l, "Buffs (%d)"), len(ch))
}

// buffName is a buff's name as the Buffs tab shows it for build b ("" when
// it has none there).
func (h changeNames) buffName(key string, b calc.Build) string {
	if id, err := strconv.Atoi(strings.TrimPrefix(strings.TrimPrefix(key, calc.ItemEffectPrefix), "ev")); err == nil && strings.HasPrefix(key, calc.ItemEffectPrefix) {
		return h.item(id)
	}
	v := buffsWindow(b, h.c, h.l)
	for _, it := range v.Active {
		if it.Key == key {
			return it.Label
		}
	}
	for _, g := range v.Groups {
		for _, it := range g.Items {
			if it.Key == key {
				return it.Label
			}
		}
	}
	return key
}

// attack: the skill the damage is shown for, or its element.
func (h changeNames) attack(a, b calc.AttackChoice) string {
	switch {
	case a.Skill != b.Skill || a.Level != b.Level:
		return fmt.Sprintf("%s: %s", tr(h.l, "Ataque"), h.skill(b.Skill))
	case a.Element != b.Element:
		e := tr(h.l, "da arma")
		if n, ok := elementPT[b.Element]; ok {
			e = tr(h.l, n)
		}
		return fmt.Sprintf("%s: %s", tr(h.l, "Elemento"), e)
	case a.Ratio != b.Ratio || a.Hits != b.Hits || a.Stack != b.Stack || a.Variant != b.Variant:
		return tr(h.l, "Ajuste do ataque")
	}
	return ""
}

// mergeKeys is a set of the keys of both maps.
func mergeKeys[K comparable, V any](a, b map[K]V) map[K]bool {
	m := map[K]bool{}
	for k := range a {
		m[k] = true
	}
	for k := range b {
		m[k] = true
	}
	return m
}
