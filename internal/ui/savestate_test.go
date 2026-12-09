package ui

import (
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/store"
)

// The footer's state: a build never saved, saved, changed since, and
// saved again once the change is undone; the page asks before closing
// only with changes left out of the saved builds.
func TestBuildState(t *testing.T) {
	h := newHarness(t)
	a := h.a
	a.Store = store.Dir(t.TempDir())
	a.OpenBuild(a.V.NewBuild(4252))
	h.waitReady()
	h.frame()
	want := func(step string, st saveState, unsaved bool) {
		t.Helper()
		h.waitReady()
		h.frame()
		if got, _ := a.buildState(); got != st || a.Unsaved() != unsaved {
			t.Errorf("%s: state %d, unsaved %v; want %d, %v", step, got, a.Unsaved(), st, unsaved)
		}
	}
	want("opened", stateUnsaved, false)

	a.Edit(func(b *calc.Build) { b.BaseLv-- })
	want("edited, never saved", stateUnsaved, true)

	a.saveBuild(true)
	if a.modal == nil {
		t.Fatal("no name asked")
	}
	a.modal.OnClose(0, "Meu build")
	a.modal = nil
	want("saved", stateSaved, false)
	if a.savedName() != "Meu build" {
		t.Errorf("name %q", a.savedName())
	}

	a.Edit(func(b *calc.Build) { b.BaseLv-- })
	want("changed after saving", stateChanged, true)

	a.Undo()
	want("undone back to the saved build", stateSaved, false)

	// Opening another build starts over from it.
	a.savedID = ""
	a.OpenBuild(a.V.NewBuild(4252))
	want("a new build", stateUnsaved, false)
}
