package calc

import (
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// Ilimitar adds +50%/Nv to the ranged damage % (×3,5 at Nv5 alone), only
// on ranged physical attacks.
func TestUnlimit(t *testing.T) {
	on := Build{Atk: AttackChoice{States: map[string]int{stateKey(unlimitState): 5}}}
	avg := func(b Build, ranged bool, long int) int64 {
		r := baseResult()
		r.Ranged = ranged
		r.Bonuses["bLongAtkRate"] = long
		return Damage(b, r, dmgCatalog(), target(0, 0, 0), Attack{}).Avg
	}
	if a, b := avg(Build{}, false, 0), avg(on, false, 0); a != b {
		t.Errorf("melee: %d with Ilimitar, want %d (no change)", b, a)
	}
	base := avg(Build{}, true, 0)
	if got, want := avg(on, true, 0), base*350/100; got != want {
		t.Errorf("ranged: %d, want %d (×3,5)", got, want)
	}
	// With +20% ranged damage already: × (100+20+250)/100, not × 1,2 × 3,5.
	if got, want := avg(on, true, 20), base*370/100; got != want {
		t.Errorf("ranged +20%%: %d, want %d", got, want)
	}
}

// Calamity Gale starts Ilimitar Nv5 itself: alone it gives Ilimitar's ×3,5,
// and with Ilimitar also on it still counts once.
func TestCalamityGaleUnlimit(t *testing.T) {
	cg, ul := stateKey(calamityState), stateKey(unlimitState)
	avg := func(states map[string]int) int64 {
		r := baseResult()
		r.Ranged = true
		return Damage(Build{Atk: AttackChoice{States: states}}, r, dmgCatalog(), target(0, 0, 0), Attack{}).Avg
	}
	base := avg(nil)
	for _, st := range []map[string]int{{cg: 1}, {cg: 1, ul: 5}, {cg: 1, ul: 2}} {
		if got, want := avg(st), base*350/100; got != want {
			t.Errorf("%v: %d, want %d (Ilimitar Nv5 once)", st, got, want)
		}
	}
	// The selector shows Ilimitar at Nv5 while Calamity Gale is on.
	st := map[string]int{cg: 1, ul: 2}
	calamityUnlimit(st)
	if st[ul] != 5 {
		t.Errorf("Ilimitar = %d with Calamity Gale, want 5", st[ul])
	}
	st = map[string]int{ul: 2}
	calamityUnlimit(st)
	if st[ul] != 2 {
		t.Errorf("Ilimitar = %d without Calamity Gale, want 2 (unchanged)", st[ul])
	}
}

// The Windhawk's Calamity Gale is a formula state only (no ranged bonus of
// its own), and Gale Storm crits only while it is on.
func TestCalamityGaleWindhawk(t *testing.T) {
	c := &gamedata.Catalog{Jobs: map[int]*gamedata.Job{
		4012: {ID: 4012, Code: "JT_SNIPER", Parent: -1},
		4257: {ID: 4257, Code: "JT_RANGER_H", Parent: 4012},
		5257: {ID: 5257, Code: "JT_WINDHAWK", Parent: 4257},
	}}
	const wh = 5257
	for _, cb := range ClassBuffsFor(c, wh) {
		if cb.Key == stateKey(calamityState) {
			t.Errorf("Calamity Gale is a class buff with scripts %v; Ilimitar gives its ranged damage", cb.Scripts)
		}
	}
	keys := map[string]bool{}
	for _, o := range StatesFor(c, "", wh) {
		keys[o.Key] = true
	}
	if !keys[stateKey(calamityState)] || !keys[stateKey(unlimitState)] {
		t.Errorf("Windhawk states %v: want Calamity Gale and Ilimitar", keys)
	}
	gs := FormulaFor(c, "", wh, "WH_GALESTORM")
	if gs == nil {
		t.Fatal("no Gale Storm formula")
	}
	in := FormulaInput{Lv: 10, BaseLv: 250, Catalog: c, States: map[string]int{}}
	if gs.CanCrit(in) {
		t.Error("Gale Storm crits without Calamity Gale")
	}
	in.States[stateKey(calamityState)] = 1
	if !gs.CanCrit(in) {
		t.Error("Gale Storm should crit with Calamity Gale")
	}
}
