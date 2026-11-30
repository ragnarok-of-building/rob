package view

import (
	"context"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// baCatalog is extraCatalog's weapon with three more options: ATQ%,
// after-cast delay and ASPD.
func baCatalog(t *testing.T) (*Views, calc.Build) {
	s, c, b := extraCatalog(t)
	c.RandomOpts[20] = &gamedata.RandomOpt{ID: 20, Name: gamedata.Text{"pt": "ATQ +%d%%"}, Script: "bonus bAtkRate,getrandomoptinfo(ROA_VALUE);"}
	c.RandomOpts[21] = &gamedata.RandomOpt{ID: 21, Name: gamedata.Text{"pt": "Pós-conjuração -%d%%"}, Script: "bonus bDelayrate,-getrandomoptinfo(ROA_VALUE);"}
	c.RandomOpts[22] = &gamedata.RandomOpt{ID: 22, Name: gamedata.Text{"pt": "ASPD +%d"}, Script: "bonus bAspd,getrandomoptinfo(ROA_VALUE);"}
	roll := []gamedata.OptRange{{ID: 17, Min: 5, Max: 25}, {ID: 18, Min: 1, Max: 9}, {ID: 20, Min: 1, Max: 5}, {ID: 21, Min: 1, Max: 10}, {ID: 22, Min: 1, Max: 1}}
	c.ItemOpts[1201] = &gamedata.ItemOpts{Positions: [][]gamedata.OptRange{roll, roll}}
	return &Views{s: s}, b
}

func TestBestOpts(t *testing.T) {
	v, b := baCatalog(t)
	ctx := context.Background()
	if sl := v.BASlots(b, "pt"); len(sl) != 1 || sl[0][0] != calc.Weapon {
		t.Fatalf("slots: %v", sl)
	}

	// Damage: ATQ alone is the best of each position; the best pair has
	// ATQ and never ATQ twice (a level 3 character misses: Precisão counts).
	r := v.BestOpts(ctx, b, calc.Weapon, GoalDamage, false, "pt")
	if r.NoTarget || r.NoRanges || len(r.Positions) != 2 {
		t.Fatalf("result: %+v", r)
	}
	if p := r.Positions[0].Picks; len(p) == 0 || p[0].Rolls[0].ID != 17 || p[0].Rolls[0].Value != 25 {
		t.Errorf("position 1: %+v", p)
	}
	if len(r.Combos) == 0 {
		t.Fatal("no pair")
	}
	ids := map[int]bool{r.Combos[0].Rolls[0].ID: true, r.Combos[0].Rolls[1].ID: true}
	if !ids[17] || len(ids) != 2 {
		t.Errorf("best pair: %+v", r.Combos[0])
	}
	for _, p := range r.Combos {
		if p.Rolls[0].ID == p.Rolls[1].ID {
			t.Errorf("pair %+v", p)
		}
	}

	// After-cast delay: a goal of the status window, as points.
	r = v.BestOpts(ctx, b, calc.Weapon, GoalAfter, false, "pt")
	if r.Base != "0%" || len(r.Positions[0].Picks) != 1 || r.Positions[0].Picks[0].Gain != "−10%" {
		t.Errorf("pós: base %q, %+v", r.Base, r.Positions[0].Picks)
	}

	// Keeping ATQ +25 in the 1st position: the 2nd cannot roll ATQ again,
	// and Aplicar puts the pick on the item.
	b = v.SetOpt(b, calc.Weapon, 0, [2]int{17, 25})
	r = v.BestOpts(ctx, b, calc.Weapon, GoalDamage, true, "pt")
	for _, p := range r.Positions[1].Picks {
		if p.Rolls[0].ID == 17 {
			t.Errorf("ATQ offered twice: %+v", p)
		}
	}
	p := r.Positions[1].Picks
	if len(p) == 0 {
		t.Fatal("nothing for position 2 with ATQ kept")
	}
	nb := v.ApplyBA(b, calc.Weapon, p[0])
	want := [2]int{p[0].Rolls[0].ID, p[0].Rolls[0].Value}
	if o := nb.Equip[calc.Weapon].Opts; len(o) != 2 || o[0] != [2]int{17, 25} || o[1] != want {
		t.Errorf("applied: %v", o)
	}

	// No target: damage asks for one, ASPD does not.
	b.Target = 0
	if r := v.BestOpts(ctx, b, calc.Weapon, GoalDamage, true, "pt"); !r.NoTarget {
		t.Error("damage without a target")
	}
	if r := v.BestOpts(ctx, b, calc.Weapon, GoalASPD, true, "pt"); r.NoTarget {
		t.Error("ASPD asks for a target")
	}
}
