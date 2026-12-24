package calc

import (
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// What the Mandraque's recording of 2026-12-15 showed.

// TestFrostedJack: Esquife de Gelo is cast under Calafrio only when the
// build casts Zero Absoluto too, and Zero Absoluto hits once per level.
func TestFrostedJack(t *testing.T) {
	jack := func(extra map[string]int) int {
		for _, a := range Autocasts(Build{}, Result{Extra: extra}, &gamedata.Catalog{}, "", false) {
			if a.Skill == "WL_JACKFROST" {
				return a.Variant
			}
		}
		t.Fatal("no Esquife de Gelo")
		return -1
	}
	if v := jack(map[string]int{"bAutoSpell WL_JACKFROST 4": 100}); v != 0 {
		t.Errorf("alone: variant %d", v)
	}
	if v := jack(map[string]int{"bAutoSpell WL_JACKFROST 4": 100, "bAutoSpell WL_FROSTMISTY 3": 70}); v != jackFrosted {
		t.Errorf("with Zero Absoluto: variant %d", v)
	}
	if f := latamByJob["JT_WARLOCK"]["WL_JACKFROST"].Pick(jackFrosted); f.Variant != "Calafrio" {
		t.Errorf("variant %d is %q", jackFrosted, f.Variant)
	}
	if n := latamByJob["JT_WARLOCK"]["WL_FROSTMISTY"].Hits(FormulaInput{Lv: 3}); n != 3 {
		t.Errorf("Zero Absoluto Nv 3: %d hits", n)
	}
}

// TestSelfStudySorcery: Mágico Autodidata gives S.ATQM +1 per level.
func TestSelfStudySorcery(t *testing.T) {
	c := &gamedata.Catalog{Skills: map[int]*gamedata.Skill{5450: {ID: 5450, Code: "HN_SELFSTUDY_SOCERY"}}}
	bonus := map[string]int{}
	LatamPassives(Build{Skills: map[int]int{5450: 5}}, c, "", bonus, map[string]int{})
	if bonus["bSMatk"] != 5 {
		t.Errorf("S.ATQM +%d, want +5", bonus["bSMatk"])
	}
}

// TestMagicPoisonBuff: Vício Mágico on the target reaches the calculator.
func TestMagicPoisonBuff(t *testing.T) {
	bonus := map[string]int{}
	applyBuffs(&Build{Buffs: map[string]int{"magicpoison": 1}}, [6]int{}, bonus, map[string]int{})
	if bonus["bMagicTaken"] != 50 {
		t.Errorf("bMagicTaken = %d, want 50", bonus["bMagicTaken"])
	}
}
