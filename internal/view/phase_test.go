package view

import (
	"os"
	"strings"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// A Meister on the next phase: a blank build starts at 260/55, a build at
// LATAM's caps moves to the phase's (and back), and the phase's list shows
// Laser Triplo's new % and times, learned skills first.
func TestPhaseViews(t *testing.T) {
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
	const meister, laser = 4253, 6003
	if b := v.NewBuildIn(meister, calc.PhaseKRO2212); b.Phase != calc.PhaseKRO2212 || b.BaseLv != 260 || b.JobLv != 55 {
		t.Errorf("blank build on the phase: %q %d/%d", b.Phase, b.BaseLv, b.JobLv)
	}
	if b := v.NewBuildIn(meister, ""); b.Phase != "" || b.BaseLv != 250 {
		t.Errorf("blank LATAM build: %q %d", b.Phase, b.BaseLv)
	}

	b := calc.Build{Job: meister, BaseLv: 250, JobLv: 50, Stats: [6]int{100, 100, 100, 1, 100, 1},
		Skills: map[int]int{laser: 5}, Target: 21067}
	calc.Normalize(&b, c)
	on := v.OnPhase(b, calc.PhaseKRO2212)
	if on.BaseLv != 260 || on.JobLv != 55 {
		t.Errorf("at the caps onto the phase: %d/%d, want 260/55", on.BaseLv, on.JobLv)
	}
	if back := v.OnPhase(on, ""); back.BaseLv != 250 || back.JobLv != 50 || back.Phase != "" {
		t.Errorf("back to LATAM: %d/%d %q", back.BaseLv, back.JobLv, back.Phase)
	}
	low := b
	low.BaseLv = 200
	if x := v.OnPhase(low, calc.PhaseKRO2212); x.BaseLv != 200 {
		t.Errorf("a level under the cap moved: %d", x.BaseLv)
	}

	rows := v.PhaseSkills(b, calc.PhaseKRO2212, "pt")
	if len(rows) == 0 || rows[0].ID != laser || !rows[0].Learned {
		t.Fatalf("Laser Triplo is not the first change: %+v", rows)
	}
	r := rows[0]
	if r.Phase == r.Latam || !r.Up || !strings.Contains(r.TPhase, "recarga 0,35s") || !strings.Contains(r.TLatam, "recarga 0,25s") {
		t.Errorf("Laser Triplo: %+v", r)
	}
	for _, x := range rows[1:] {
		if x.Learned {
			t.Errorf("%s learned after the unlearned ones", x.Name)
		}
		if x.Latam == x.Phase && x.TLatam == "" {
			t.Errorf("%s listed with no change", x.Name)
		}
	}
	if v.PhaseSkills(b, "", "pt") != nil {
		t.Error("LATAM has no changes to list")
	}
}
