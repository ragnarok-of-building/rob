package ui

import (
	"testing"

	"ragnarok-of-building/internal/calc"
)

// The phase in the screens: the build moves to the next phase and back,
// a phase comparison computes the build on the other phase without
// touching it and outlives the equipment comparison, "Usar esta fase"
// moves the build, and a new build of a class keeps the phase.
func TestPhaseFlow(t *testing.T) {
	h := newHarness(t)
	a := h.a
	a.SetBuild(a.V.NewBuild(4253)) // Meister, LATAM 250/50
	h.waitReady()
	if b := a.Build(); b.Phase != "" || b.BaseLv != 250 {
		t.Fatalf("start: %q %d", b.Phase, b.BaseLv)
	}
	h.frame() // the selector and banner draw

	a.setPhase(calc.PhaseKRO2212)
	h.waitReady()
	if b := a.Build(); b.Phase != calc.PhaseKRO2212 || b.BaseLv != 260 || b.JobLv != 55 {
		t.Fatalf("on the phase: %q %d/%d", b.Phase, b.BaseLv, b.JobLv)
	}
	h.frame()

	// Compare with LATAM: the build stays on the phase.
	a.comparePhase("")
	h.waitCompare()
	cv, ok := a.compareView()
	if !ok || cv.Build.Phase != "" || cv.Build.BaseLv != 250 || a.Build().Phase != calc.PhaseKRO2212 {
		t.Fatalf("comparison: %q %d (ready %v); build %q", cv.Build.Phase, cv.Build.BaseLv, ok, a.Build().Phase)
	}
	if got := a.compareSummary(); got != "↔ LATAM atual" {
		t.Errorf("summary %q", got)
	}
	h.frame()

	// An equipment slot joins and leaves: the phase comparison stays.
	a.openCompare(calc.HeadLow)
	a.closeCompare(calc.HeadLow)
	if a.ecmp.phase == nil || *a.ecmp.phase != "" {
		t.Fatal("closing the last slot ended the phase comparison")
	}

	// Usar esta fase: the build goes back to LATAM and the comparison ends.
	id := *a.ecmp.phase
	a.clearPhaseCompare()
	a.setPhase(id)
	h.waitReady()
	if b := a.Build(); b.Phase != "" || b.BaseLv != 250 || a.compareOn() {
		t.Fatalf("after using LATAM: %q %d, comparing %v", b.Phase, b.BaseLv, a.compareOn())
	}

	// Ctrl+Z goes back onto the phase.
	a.Undo()
	h.waitReady()
	if b := a.Build(); b.Phase != calc.PhaseKRO2212 {
		t.Fatalf("undo: phase %q", b.Phase)
	}
	if nb := a.V.NewBuildIn(4252, a.Build().Phase); nb.Phase != calc.PhaseKRO2212 || nb.BaseLv != 260 {
		t.Fatalf("a new build left the phase: %q %d", nb.Phase, nb.BaseLv)
	}
}

// Switching class from the class list on the phase, with "O que muda" open:
// the build's skills are nil right then, and the list must not crash
// (it did, picking Falcão dos Ventos).
func TestPhaseClassSwitch(t *testing.T) {
	h := newHarness(t)
	a := h.a
	a.SetBuild(a.V.NewBuildIn(4252, calc.PhaseKRO2212))
	h.waitReady()
	a.phase.list.Open, a.phase.list.init = true, true
	h.frame()
	a.Edit(func(b *calc.Build) { b.Job = 4257; b.Skills = nil; b.Traits = [6]int{} }) // as classList
	h.waitReady()
	h.frame()
	if b := a.Build(); b.Job != 4257 || b.Phase != calc.PhaseKRO2212 {
		t.Fatalf("after the switch: job %d, phase %q", b.Job, b.Phase)
	}
	if len(a.phase.rows) == 0 {
		t.Error("the Falcão dos Ventos list is empty")
	}
}
