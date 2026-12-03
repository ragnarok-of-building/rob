package calc

import (
	"path/filepath"
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// Picking another class takes off the weapon and ammunition it cannot use:
// a Gatling and its bullets leave a Falcão dos Ventos; arrows stay with a
// Trovador (instruments fire them), cannonballs with a Bioquímico (Carrinho
// Canhão throws them), kunai leave a Falcão dos Ventos.
func TestChangeJob(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	const (
		dragonKnight, meister, windhawk, biolo, troubadour, nightWatch, shinkiro = 4252, 4253, 4257, 4259, 4263, 4306, 4304
		gatling, bow, bullet, arrow, cannonball, kunai                          = 13157, 1701, 13200, 1750, 18000, 1220001
		cap                                                                      = 2220 // a headgear anyone wears
	)
	for _, id := range []int{gatling, bow, bullet, arrow, cannonball, kunai, cap} {
		if c.Items[id] == nil {
			t.Skipf("catalog without item %d", id)
		}
	}
	cases := []struct {
		from, to     int
		weapon, ammo int
		keepW, keepA bool
	}{
		{nightWatch, windhawk, gatling, bullet, false, false},
		{nightWatch, nightWatch, gatling, bullet, true, true},
		{windhawk, troubadour, bow, arrow, true, true},
		{windhawk, dragonKnight, bow, arrow, false, false},
		{meister, biolo, 0, cannonball, true, true},
		{meister, dragonKnight, 0, cannonball, true, false},
		{shinkiro, windhawk, 0, kunai, true, false},
	}
	for _, k := range cases {
		b := Build{Job: k.from, Equip: map[string]Equip{HeadTop: {Item: cap}, Ammo: {Item: k.ammo}},
			Skills: map[int]int{1: 1}, Traits: [6]int{5}}
		if k.weapon != 0 {
			b.Equip[Weapon] = Equip{Item: k.weapon}
		}
		removed := ChangeJob(&b, c, k.to, "pt")
		_, w := b.Equip[Weapon]
		_, a := b.Equip[Ammo]
		if k.weapon != 0 && w != k.keepW || a != k.keepA {
			t.Errorf("%d -> %d: weapon kept %v (want %v), ammo kept %v (want %v); removed %v", k.from, k.to, w, k.keepW, a, k.keepA, removed)
		}
		if _, ok := b.Equip[HeadTop]; !ok {
			t.Errorf("%d -> %d: the headgear came off", k.from, k.to)
		}
		if b.Job != k.to || b.Skills != nil || b.Traits != [6]int{} {
			t.Errorf("%d -> %d: job %d, skills %v, traits %v", k.from, k.to, b.Job, b.Skills, b.Traits)
		}
	}
}
