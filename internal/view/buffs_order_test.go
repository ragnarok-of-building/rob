package view

import (
	"os"
	"path/filepath"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// The Buffs window's active skills follow the skill trees, the class's own
// first; Concentrar sits there for the archer classes and nowhere for the
// others.
func TestBuffsWindowOwnSkills(t *testing.T) {
	path := filepath.Join("..", "..", "data", "gen", "catalog.json.gz")
	if _, err := os.Stat(path); err != nil {
		t.Skip("no generated catalog")
	}
	c, err := gamedata.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	jobOf := map[string]int{}
	for id, j := range c.Jobs {
		jobOf[j.Code] = id
	}
	codeOf := map[int]string{}
	for _, s := range c.Skills {
		codeOf[s.ID] = s.Code
	}
	win := func(job string) buffsView {
		return buffsWindow(calc.Build{Job: jobOf[job], Buffs: map[string]int{"concentration": 10}}, c, "pt")
	}
	inGroups := func(v buffsView) bool {
		for _, g := range v.Groups {
			for _, it := range g.Items {
				if it.Key == "concentration" {
					return true
				}
			}
		}
		return false
	}

	v := win("JT_WINDHAWK")
	var got []string
	for _, it := range v.Active {
		got = append(got, codeOf[it.SkillID])
	}
	want := []string{"WH_CALAMITYGALE", "RA_FEARBREEZE", "RA_UNLIMIT", "SN_WINDWALK", "SN_SIGHT", "AC_CONCENTRATION"}
	if len(got) != len(want) {
		t.Fatalf("Windhawk active skills %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Windhawk active skills %v, want %v", got, want)
		}
	}
	if last := v.Active[len(v.Active)-1]; last.State || last.Value != 10 {
		t.Errorf("Concentrar row %+v: want the buff (not a state) at Nv 10", last)
	}
	if inGroups(v) {
		t.Error("Windhawk: Concentrar also listed with the party buffs")
	}

	v = win("JT_SHADOW_CROSS")
	for _, it := range v.Active {
		if it.Key == "concentration" {
			t.Error("Shadow Cross shows Concentrar")
		}
	}
	if inGroups(v) {
		t.Error("Shadow Cross: Concentrar listed with the party buffs")
	}
}
