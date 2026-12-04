package view

import (
	"math"
	"path/filepath"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// The Ciclo tab: each step's damage is the damage table's, the lap adds
// them up over the time calc.CycleClock gives, and an attack the build no
// longer has is left out.
func TestCycleView(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	v, _ := New(Options{Catalog: c})
	b := v.NewBuild(4302) // Mestre Celestial
	b.Stats = [6]int{120, 1, 80, 80, 120, 120}
	b.Skills = map[int]int{}
	ids := map[string]int{}
	for _, s := range calc.ChainSkills(c, 4302) {
		b.Skills[s.ID] = s.MaxLv
		ids[s.Code] = s.ID
	}
	eg, fi := ids["SKE_STAR_CANNON"], ids["SKE_ALL_IN_THE_SKY"]
	if eg == 0 || fi == 0 {
		t.Skip("catalog without the Mestre Celestial's skills")
	}
	b.Atk = calc.AttackChoice{Skill: eg, Level: b.Skills[eg]}
	b.Target = 21539 // Discarded Intermediate Rgan
	b.Cycle = []int{eg, fi, fi, 0}

	bv := v.Build(b, "pt")
	cv := bv.Cycle
	if cv == nil || len(cv.Steps) != 4 {
		t.Fatalf("cycle: %+v", cv)
	}
	table := map[int]float64{}
	for _, row := range bv.D.Table {
		table[row.ID] = row.Expected
	}
	sum, ms := 0.0, 0
	for i, st := range cv.Steps {
		if st.Missing || st.Expected != table[st.Skill] || st.Expected <= 0 {
			t.Errorf("step %d (%s): %+v, want the table's %v", i+1, st.Name, st, table[st.Skill])
		}
		sum += st.Expected
		ms += st.Ms()
	}
	if math.Abs(cv.Damage-sum) > 1e-6 {
		t.Errorf("lap damage %v, want the steps' %v", cv.Damage, sum)
	}
	// Explosão Galática's 5 s cooldown sets the lap: the last step waits.
	if cv.LapMs < 5000 || float64(ms) != cv.LapMs {
		t.Errorf("lap %v ms, steps add up to %d", cv.LapMs, ms)
	}
	if cv.IdleMs == 0 || cv.IdleStep < 0 {
		t.Errorf("no step waits: %+v", cv)
	}
	if cv.Steps[2].WaitMs == 0 {
		t.Errorf("the second Firmamento does not wait for its cooldown: %+v", cv.Steps[2])
	}
	if math.Abs(cv.DPS-cv.Damage*1000/cv.LapMs) > 1e-6 || cv.MainDPS <= 0 {
		t.Errorf("DPS %v, main %v", cv.DPS, cv.MainDPS)
	}
	if cv.KillUses < 1 || cv.KillMs < 0 {
		t.Errorf("never kills: %+v", cv)
	}
	if len(cv.Options) != len(bv.D.Table) || cv.Options[0].Skill != bv.D.Table[0].ID {
		t.Errorf("options %+v, want the damage table", cv.Options)
	}

	// A skill the build no longer has stays as a step, out of the lap.
	delete(b.Skills, fi)
	cv = v.Build(b, "pt").Cycle
	if !cv.Steps[1].Missing || !cv.Steps[2].Missing || cv.Steps[1].Ms() != 0 {
		t.Errorf("Firmamento unlearned: %+v", cv.Steps)
	}
	if want := cv.Steps[0].Expected + cv.Steps[3].Expected; math.Abs(cv.Damage-want) > 1e-6 {
		t.Errorf("lap damage %v, want %v", cv.Damage, want)
	}

	// The cycle goes with the build's code (saved builds, shared links).
	if got, ok := DecodeBuild(EncodeBuild(b)); !ok || len(got.Cycle) != 4 || got.Cycle[0] != eg {
		t.Errorf("decoded cycle %v", got.Cycle)
	}
}
