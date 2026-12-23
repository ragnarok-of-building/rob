package calc

import (
	"math"
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// TestAutocastTriggers: what each rAthena trigger goes off on.
func TestAutocastTriggers(t *testing.T) {
	c := &gamedata.Catalog{Skills: map[int]*gamedata.Skill{}}
	count := func(key, on string, magic, ranged bool) int {
		return len(Autocasts(Build{}, Result{Extra: map[string]int{key: 50}, Ranged: ranged}, c, on, magic))
	}
	for _, x := range []struct {
		key                         string
		melee, bow, physical, spell int // basic attacks, then skills
	}{
		{"bAutoSpell X 3", 1, 1, 0, 0},
		{"bAutoSpell X 3 @1", 1, 1, 0, 0},
		{"bAutoSpell X 3 @0", 1, 1, 0, 0}, // aimed at the user: still hits around
		{"bAutoSpell X 3 @1 BF_WEAPON|BF_SHORT", 1, 0, 0, 0},
		{"bAutoSpell X 3 @1 BF_SHORT", 1, 0, 0, 0},
		{"bAutoSpell X 3 @1 BF_LONG", 0, 1, 0, 0},
		{"bAutoSpell X 3 @1 BF_SHORT|BF_LONG", 1, 1, 0, 0},
		{"bAutoSpell X 3 @1 BF_MAGIC", 0, 0, 0, 1},
		{"bAutoSpell X 3 @1 BF_WEAPON|BF_SKILL", 0, 0, 1, 0},
		{"bAutoSpellOnSkill A X 3", 0, 0, 1, 1},
		{"bAutoSpellOnSkill A X 3 @1", 0, 0, 1, 1}, // here 1 is the user
		{"bAutoSpellOnSkill B X 3", 0, 0, 0, 0},
		{"bAutoSpellWhenHit X 3", 0, 0, 0, 0},
		{"bAutoSpell ABC_FROM_THE_ABYSS 5", 0, 0, 0, 0}, // a buff
	} {
		got := [4]int{count(x.key, "", false, false), count(x.key, "", false, true), count(x.key, "A", false, false), count(x.key, "A", true, false)}
		if want := [4]int{x.melee, x.bow, x.physical, x.spell}; got != want {
			t.Errorf("%s: %v, want %v", x.key, got, want)
		}
	}
}

// TestClassAutocasts: Invocação do Abismo's chances and orbs (bROWiki), and
// Desejo das Sombras's level and chance (the client's table).
func TestClassAutocasts(t *testing.T) {
	c := &gamedata.Catalog{Skills: map[int]*gamedata.Skill{
		5317: {ID: 5317, Code: "ABC_FROM_THE_ABYSS"}, 5321: {ID: 5321, Code: "ABC_ABYSS_SQUARE"},
		83: {ID: 83, Code: "WZ_METEOR"}, 2213: {ID: 2213, Code: "WL_COMET"}}}
	b := Build{Skills: map[int]int{5317: 5, 5321: 4, 83: 10, 2213: 5}}
	if got := Autocasts(b, Result{}, c, "", false); len(got) != 0 {
		t.Fatalf("nothing on: %+v", got)
	}
	b.Atk.States = map[string]int{stateKey("From the Abyss"): 3, stateKey("Auto Shadow Spell"): 10}
	got := map[string]Autocast{}
	for _, a := range Autocasts(b, Result{}, c, "", false) {
		got[a.Skill] = a
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if o := got["ABC_FROM_THE_ABYSS"]; o.Lv != 3 || !near(o.Rate, .09) || !near(o.MaxPerSec, .5) {
		t.Errorf("orbs %+v", o)
	}
	if s := got["ABC_ABYSS_SQUARE"]; s.Lv != 4 || !near(s.Rate, .04) || s.Variant != squareInside {
		t.Errorf("Fenda %+v", s)
	}
	if m := got["WZ_METEOR"]; m.Lv != 7 || !near(m.Rate, .15) {
		t.Errorf("meteors %+v", m)
	}
	if len(got) != 3 { // a 3rd class spell is not cast
		t.Errorf("%+v", got)
	}
	if n := len(Autocasts(b, Result{}, c, "ABC_DEFT_STAB", false)); n != 0 {
		t.Errorf("%d casts on a skill", n)
	}
}
