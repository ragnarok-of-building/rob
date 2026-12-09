package view

import (
	"context"
	"os"
	"strings"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// TestRateGoals: the EXP and drop goals add the gear's bonuses (Uniforme de
// Kafra: +5% each) and the rate items' (VIP +20% each, Goma de Mascar drop
// +100%), and the Buffs window lists those items in a group of their own.
func TestRateGoals(t *testing.T) {
	const path = "../../data/gen/catalog.json.gz"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no generated catalog")
	}
	c, err := gamedata.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	const kafra, gum, vip = 15186, 12210, 23207
	if c.Items[kafra] == nil || c.Items[gum] == nil || c.Items[vip] == nil {
		t.Skip("catalog without the items")
	}
	v, err := New(Options{Catalog: c})
	if err != nil {
		t.Fatal(err)
	}
	s := v.s
	b := calc.Build{Job: 1, BaseLv: 99, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1},
		Equip: map[string]calc.Equip{calc.Armor: {Item: kafra}},
		Buffs: map[string]int{calc.ConsumableKey(gum): 1, calc.ConsumableKey(vip): 1}}
	calc.Normalize(&b, c)
	exp := goalValue(GoalExp, s.optScore(b, GoalExp))
	drop := goalValue(GoalDrop, s.optScore(b, GoalDrop))
	if exp != 25 || drop != 125 {
		t.Errorf("EXP %v (want 5 + 20), drop %v (want 5 + 20 + 100)", exp, drop)
	}
	if got := goalText(GoalDrop, s.optScore(b, GoalDrop), "pt"); got != "+125%" {
		t.Errorf("drop text %q", got)
	}
	found := false
	for _, g := range buffGroups(b, c, "pt") {
		if g.Name != "EXP e drop" {
			continue
		}
		for _, it := range g.Items {
			if it.ItemID == gum && it.Label == "Goma de Mascar (drop +100%)" && it.Value == 1 {
				found = true
			}
			if it.ItemID == vip && it.Label != "VIP (1, 7 ou 30 dias) (EXP +20%, drop +20%)" {
				t.Errorf("VIP label %q", it.Label)
			}
		}
	}
	if !found {
		t.Error("no Goma de Mascar on in the EXP e drop group")
	}
}

// The optimizer by EXP suggests armor that gives EXP.
func TestRateGoalOptimize(t *testing.T) {
	const path = "../../data/gen/catalog.json.gz"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no generated catalog")
	}
	c, err := gamedata.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(Options{Catalog: c})
	if err != nil {
		t.Fatal(err)
	}
	b := calc.Build{Job: 1, BaseLv: 99, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1}}
	calc.Normalize(&b, c)
	res := v.Optimize(context.Background(), b, OptOptions{Goal: GoalExp, Items: true}, "pt")
	for _, g := range res.Groups {
		if g.Slot != calc.Armor || len(g.Options) == 0 {
			continue
		}
		top := g.Options[0]
		nb := cloneBuild(b)
		nb.Equip[calc.Armor] = calc.Equip{Item: top.Item.ID}
		calc.Normalize(&nb, c)
		if exp, _ := calc.Rates(calc.Compute(nb, c), nil); exp <= 0 {
			t.Errorf("best armor for EXP %s gives none", top.Item.Name)
		}
		t.Logf("armor: %s %s", top.Item.Name, top.Gain)
		return
	}
	t.Error("no armor suggested for EXP")
}

// TestLaterItem: a Mochila de Amistr gives nothing at +0 (EXP and drop =
// refine ÷ 2), so the optimizer by drop lists it as paying off at a higher
// refine, with its steps, applied at one of them.
func TestLaterItem(t *testing.T) {
	const path = "../../data/gen/catalog.json.gz"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no generated catalog")
	}
	c, err := gamedata.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(Options{Catalog: c})
	if err != nil {
		t.Fatal(err)
	}
	b := calc.Build{Job: 1, BaseLv: 200, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1}}
	calc.Normalize(&b, c)
	res := v.Optimize(context.Background(), b, OptOptions{Goal: GoalDrop, Items: true}, "pt")
	for _, g := range res.Groups {
		if g.Slot != calc.Garment {
			continue
		}
		for _, o := range g.Options {
			if !o.Later || !strings.Contains(o.Item.Name, "Amistr") {
				continue
			}
			if len(o.Steps) == 0 || o.Refine < 10 || o.Steps[len(o.Steps)-1].Gain != "+10%" {
				t.Errorf("%s: refine %d, steps %+v", o.Item.Name, o.Refine, o.Steps)
			}
			return
		}
	}
	t.Error("no Mochila de Amistr for drop at +0")
}
