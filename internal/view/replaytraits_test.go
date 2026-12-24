package view

import (
	"strings"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
	"ragnarok-of-building/internal/replay"
)

// TestMissingTraits: a recording without CON gets it from the game's HIT,
// P.ATQ and S.ATQM only when the three agree; the others go in the note.
func TestMissingTraits(t *testing.T) {
	c, err := gamedata.Load("../../data/gen/catalog.json.gz")
	if err != nil {
		t.Skip(err)
	}
	job := 0
	for id, j := range c.Jobs {
		if j.Fourth {
			job = max(job, id)
		}
	}
	b := calc.Build{Job: job, BaseLv: 248, JobLv: 50, Stats: [6]int{1, 100, 1, 120, 100, 1}, Equip: map[string]calc.Equip{}, Skills: map[int]int{}}
	b.Traits[calc.SPL] = 100
	real := b.Clone()
	real.Traits[calc.CON] = 83
	r := calc.Compute(real, c)
	snap := &replay.Snapshot{Traits: map[int]int{calc.POW: 0, calc.SPL: 100},
		Params: map[int]int{replay.ParamHIT: r.HIT, replay.ParamPATK: r.PATK, replay.ParamSMATK: r.SMATK}}

	got := b.Clone()
	notes := missingTraits(&got, snap, c)
	if got.Traits[calc.CON] != 83 || len(notes) != 2 || !strings.Contains(notes[1], "STA, WIS, CRT.") {
		t.Errorf("CON %d, notes %q", got.Traits[calc.CON], notes)
	}
	for _, n := range notes {
		if tr("en", n) == n {
			t.Errorf("not translated: %q", n)
		}
	}

	snap.Params[replay.ParamPATK] += 3 // something else is missing too
	got = b.Clone()
	notes = missingTraits(&got, snap, c)
	if got.Traits[calc.CON] != 0 || len(notes) != 1 || !strings.Contains(notes[0], "CON") {
		t.Errorf("values that disagree: CON %d, notes %q", got.Traits[calc.CON], notes)
	}
}
