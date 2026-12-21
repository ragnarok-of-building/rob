package view

import (
	"strings"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// TestGoodAndEvil: every class has its crown, boots and set weapons; the
// enchants fit, every bonus of their scripts is understood, and the sets
// change the numbers.
func TestGoodAndEvil(t *testing.T) {
	c, v := stressCatalog(t)
	slotOf := func(it *gamedata.Item) string {
		for _, sl := range calc.Slots {
			if calc.Fits(it, sl) {
				return sl
			}
		}
		return ""
	}
	preview, crowns, boots, weapons := 0, map[int]int{}, map[int]int{}, map[int]int{}
	for id, it := range c.Items {
		// The gear, not the refining hammers that share its name. By the PT
		// family name: the client's English ones vary (Inquisitor Ambivalent Boots).
		pt := it.Name["pt"]
		ge := (strings.HasPrefix(pt, "Coroa Ambivalente") || strings.HasPrefix(pt, "Bota Ambivalente")) && (it.Type == "Armor" || it.Type == "Weapon")
		if it.Preview {
			preview++
			if !strings.Contains(it.Name["pt"], "(em breve)") || len(it.Desc["pt"]) == 0 {
				t.Errorf("%d %v: name or description missing", id, it.Name)
			}
			if it.SubType != "Enchant" && (slotOf(it) == "" || it.Script == "") {
				t.Errorf("%d %s: no slot or bonuses", id, it.Name["pt"])
			}
		}
		if !ge && !(it.Preview && it.Type == "Weapon") {
			continue
		}
		who := 0
		for jid, j := range c.Jobs {
			if !j.Fourth || !j.CanEquip(it) {
				continue
			}
			who++
			switch {
			case it.Type == "Weapon":
				weapons[jid]++
			case calc.Fits(it, calc.Shoes):
				boots[jid]++
			default:
				crowns[jid]++
			}
		}
		if who == 0 {
			t.Errorf("%d %s: nobody can wear it", id, it.Name["pt"])
		}
		if len(c.Enchants[id][2]) == 0 || len(c.Enchants[id][3]) == 0 {
			t.Errorf("%d %s: no enchants", id, it.Name["pt"])
		}
	}
	for jid, j := range c.Jobs {
		if j.Fourth && len(j.Tree) > 0 && (crowns[jid] == 0 || boots[jid] != 1) {
			t.Errorf("%d %s: %d crowns, %d boots", jid, j.Code, crowns[jid], boots[jid])
		}
	}
	t.Logf("%d preview items, weapons per class %v", preview, weapons)

	// Dragon Knight: Execution Great Sword +9 [B], crown +9, Dom Infernal:
	// Hack and Slash +12 (4 x 9/3) +10 (B) +15 (Dom Infernal).
	b := calc.Build{Job: 4252, BaseLv: 250, JobLv: 50, Stats: [6]int{100, 100, 100, 100, 100, 100}, Skills: map[int]int{}, Equip: map[string]calc.Equip{
		calc.Weapon:  {Item: 600041, Refine: 9, Grade: 3},
		calc.HeadTop: {Item: 400374, Refine: 9, Cards: [4]int{0, 0, 312021}},
	}}
	calc.Normalize(&b, c)
	if b.Equip[calc.HeadTop].Item != 400374 || b.Equip[calc.HeadTop].Cards[2] != 312021 || b.Equip[calc.Weapon].Item != 600041 {
		t.Fatalf("not equipped: %+v", b.Equip)
	}
	with := calc.Compute(b, c)
	nb := cloneBuild(b)
	delete(nb.Equip, calc.HeadTop)
	without := calc.Compute(nb, c)
	diff := map[string]int{}
	for k, x := range with.Extra {
		if strings.Contains(k, "DK_HACKANDSLASHER") {
			diff[k] = x - without.Extra[k]
		}
	}
	found := false
	for _, x := range diff {
		found = found || x == 37
	}
	if !found {
		t.Errorf("Hack and Slash from the set: %v, want +37", diff)
	}
	_ = v
}

// TestDomSets: both Doms tell every class's set, once, and the sets LATAM
// has already (crown, weapon and Dom) count once.
func TestDomSets(t *testing.T) {
	c, _ := stressCatalog(t)
	if _, err := New(Options{Catalog: c}); err != nil { // again: no repeated text
		t.Fatal(err)
	}
	for _, dom := range []int{312014, 312021} {
		text := c.Items[dom].Desc["pt"]
		n, titles := 0, 0
		for _, ln := range text {
			if strings.Contains(ln, "Conjunto^") {
				n++
			}
			if strings.Contains(ln, "ainda não chegaram") {
				titles++
			}
		}
		if n != 23 || titles != 1 { // one per crown, two for Troubadour/Trouvere
			t.Errorf("%s: %d sets, %d titles, want 23 and 1", c.Items[dom].Name["pt"], n, titles)
		}
		full := strings.Join(text, "\n")
		for _, cb := range c.Combos {
			if len(cb.Items) == 3 && cb.Items[0] >= 400374 && cb.Items[0] <= 400395 {
				for _, id := range cb.Items {
					w := c.Items[id]
					has := false
					for _, x := range cb.Items {
						has = has || x == dom
					}
					if has && w.Type == "Weapon" && !strings.Contains(full, w.Name["pt"]) {
						t.Errorf("%s does not tell the set with %s", c.Items[dom].Name["pt"], w.Name["pt"])
					}
				}
			}
		}
	}
	for id, it := range c.Items {
		if it.Preview && it.SubType == "Enchant" && strings.HasPrefix(it.Name["pt"], "Essência") && !strings.Contains(strings.Join(it.Desc["pt"], "\n"), "Conjunto^") {
			t.Errorf("%d %s tells no set", id, it.Name["pt"])
		}
	}
	// Arcana crown + Báculo Celestial + Dom Celestial: Gelo Cortante +15 once.
	for dom, want := range map[int]int{0: 0, 312014: 15} {
		b := calc.Build{Job: 4255, BaseLv: 250, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1}, Equip: map[string]calc.Equip{
			calc.Weapon: {Item: 640037}, calc.HeadTop: {Item: 400376, Cards: [4]int{0, 0, dom}}}}
		calc.Normalize(&b, c)
		r := calc.Compute(b, c)
		nb := cloneBuild(b)
		e := nb.Equip[calc.HeadTop]
		e.Cards[2] = 0
		nb.Equip[calc.HeadTop] = e
		r0 := calc.Compute(nb, c)
		for k, x := range r.Extra {
			if strings.HasPrefix(k, "bSkillAtk") && strings.Contains(k, "AG_FROZEN_SLASH") && x-r0.Extra[k] != want {
				t.Errorf("Dom %d: Gelo Cortante +%d, want +%d", dom, x-r0.Extra[k], want)
			}
		}
	}
}

// TestMagistralPreview: every 4th class has its Magistral shadow set (the
// client's or a preview), each piece with souls in the 2nd position and
// traits in the 3rd; a Dragon Knight's set and soul change the numbers.
func TestMagistralPreview(t *testing.T) {
	c, _ := stressCatalog(t)
	pieces := map[int]int{}
	for id := 24800; id <= 24871; id++ {
		it := c.Items[id]
		if it == nil {
			continue
		}
		if len(c.Enchants[id][2]) == 0 || len(c.Enchants[id][3]) == 0 {
			t.Errorf("%d %s: enchants %v", id, it.Name["pt"], c.Enchants[id])
		}
		// English as the client's (Master Imperial Guard Armor): "master" finds them.
		if it.Preview && !strings.HasPrefix(it.Name["en"], "Master ") {
			t.Errorf("%d: English name %q", id, it.Name["en"])
		}
		for _, s := range it.Desc["en"] {
			if strings.HasPrefix(s, "M. ") {
				t.Errorf("%d: set list names %q", id, s)
			}
		}
		for _, e := range c.Enchants[id][2] {
			if c.Items[e] == nil || c.Items[e].Name["pt"] == "" || strings.Contains(c.Items[e].Name["pt"], "Soul") {
				t.Errorf("%d: soul %d unnamed", id, e)
			}
		}
		for jid, j := range c.Jobs {
			if j.Fourth && j.CanEquip(it) {
				pieces[jid]++
			}
		}
	}
	for jid, j := range c.Jobs {
		if j.Fourth && len(j.Tree) > 0 && pieces[jid] != 4 {
			t.Errorf("%s: %d Magistral pieces, want 4", j.Code, pieces[jid])
		}
	}

	// Malha + Greva Magistral (Cavaleiro Draconiano) +10 with the Escudo
	// Sombrio Magistral: traits +2 each piece; Alma de Espada
	// Alada in the armor: +2 + 10/2 = +7%.
	b := calc.Build{Job: 4252, BaseLv: 250, JobLv: 50, Stats: [6]int{100, 100, 100, 100, 100, 100}, Skills: map[int]int{}, Equip: map[string]calc.Equip{
		calc.ShArmor:  {Item: 24800, Refine: 10, Cards: [4]int{0, 0, 312200}},
		calc.ShShoes:  {Item: 24801, Refine: 10},
		calc.ShShield: {Item: 24793, Refine: 10},
	}}
	calc.Normalize(&b, c)
	if b.Equip[calc.ShArmor].Cards[2] != 312200 {
		t.Fatalf("soul not kept: %+v", b.Equip[calc.ShArmor])
	}
	r := calc.Compute(b, c)
	if got := r.Extra[`bSkillAtk DK_SERVANTWEAPON_ATK`] + r.Extra[`bSkillAtk DK_SERVANTWEAPON`]; got != 7 {
		t.Errorf("Espada Alada +%d%%, want +7 (extra %v)", got, r.Extra)
	}
	nb := cloneBuild(b)
	delete(nb.Equip, calc.ShShield)
	r0 := calc.Compute(nb, c)
	if d := r.Traits[calc.POW].Bonus - r0.Traits[calc.POW].Bonus; d != 2+2 {
		t.Errorf("POD from the set: +%d, want +4 (2 + 2: traits +2 each piece)", d)
	}
}
