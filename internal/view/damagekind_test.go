package view

import (
	"os"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// TestDamageKind: an Arch Mage's Mystery Illusion is magic, a basic attack
// physical, a cycle of both is both; the trait comparison leaves out the
// rows of the other kind (ATQ and P.ATQ for a magic skill).
func TestDamageKind(t *testing.T) {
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
	job, skill := 0, 0
	for id, j := range c.Jobs {
		if j.Code == "JT_ARCH_MAGE" {
			job = id
		}
	}
	for id, sk := range c.Skills {
		if sk.Code == "AG_MYSTERY_ILLUSION" {
			skill = id
		}
	}
	if job == 0 || skill == 0 {
		t.Skip("catalog without the Arch Mage")
	}
	b := calc.Build{Job: job, BaseLv: 250, JobLv: 50, Stats: [6]int{1, 1, 1, 130, 100, 1}, Traits: [6]int{0, 0, 0, 0, 0, 0}, Target: 21067,
		Skills: map[int]int{skill: 5}, Atk: calc.AttackChoice{Skill: skill, Level: 5}}
	calc.Normalize(&b, c)
	s := v.s
	if k := s.damageKind(b); !k.magic || k.phys {
		t.Errorf("Mystery Illusion: %+v, want magic", k)
	}
	basic := cloneBuild(b)
	basic.Atk = calc.AttackChoice{}
	if k := s.damageKind(basic); k.magic || !k.phys {
		t.Errorf("basic attack: %+v, want physical", k)
	}
	both := cloneBuild(b)
	both.Cycle = []int{skill, 0}
	if k := s.damageKind(both); !k.magic || !k.phys {
		t.Errorf("cycle of both: %+v, want both", k)
	}

	// POW against SPL: ATQ and P.ATQ change, but the skill is magic.
	pow, spl := cloneBuild(b), cloneBuild(b)
	pow.Traits[0], spl.Traits[3] = 100, 100
	labels := map[string]bool{}
	for _, row := range s.traitRows([]TraitCol{{Build: pow}, {Build: spl}}, GoalDamage, "pt") {
		labels[row.Label] = true
	}
	if labels["ATQ"] || labels["P.ATQ"] || !labels["S.ATQM"] {
		t.Errorf("rows %v: want S.ATQM and no ATQ, P.ATQ", labels)
	}
}
