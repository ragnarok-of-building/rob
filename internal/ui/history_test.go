package ui

import (
	"strings"
	"testing"

	"gioui.org/io/key"

	"ragnarok-of-building/internal/calc"
)

// The history list names the last changes, newest first, and a pick goes
// back to before that change; Ctrl+Y takes the changes again.
func TestHistory(t *testing.T) {
	h := newHarness(t)
	a := h.a
	start := a.Build().Stats
	for i := range 3 {
		a.Edit(func(b *calc.Build) { b.Stats[i] += 5 })
		h.waitReady()
	}
	lines := a.historyLines()
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "VIT") {
		t.Fatalf("lines %q", lines)
	}
	if !strings.Contains(lines[2], "FOR") {
		t.Errorf("oldest line %q, want FOR's change", lines[2])
	}

	if !a.Shortcut("V", key.ModAlt, true) {
		t.Fatal("Alt+V is not a shortcut")
	}
	h.frame()
	if !a.Desk.PopupOpen(&a.hlist.dd) {
		t.Fatal("Alt+V did not open the history")
	}
	a.Desk.ClosePopup()

	a.UndoTo(2) // back to before the second change: only FOR's left
	h.frame()
	h.waitReady()
	want := start
	want[0] += 5
	if got := a.Build().Stats; got != want {
		t.Fatalf("after going back 2: %v, want %v", got, want)
	}
	for range 2 {
		a.Redo()
		h.waitReady()
	}
	want[1], want[2] = want[1]+5, want[2]+5
	if got := a.Build().Stats; got != want {
		t.Errorf("after redoing 2: %v, want %v", got, want)
	}
}
