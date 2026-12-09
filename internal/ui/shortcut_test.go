package ui

import (
	"testing"

	"gioui.org/io/key"

	"ragnarok-of-building/internal/calc"
)

// The shortcuts the browser page hands over: only the app's are taken, and
// they do what the window's own keys do.
func TestShortcut(t *testing.T) {
	h := newHarness(t)
	a := h.a
	for _, c := range []struct {
		letter string
		mods   key.Modifiers
		want   bool
	}{
		{"S", key.ModCtrl, true}, {"S", key.ModCommand, true}, {"Z", key.ModCtrl, true},
		{"Z", key.ModCtrl | key.ModShift, true}, {"Y", key.ModCtrl, true}, {"O", key.ModAlt, true},
		{"S", 0, false}, {"P", key.ModCtrl, false}, {"X", key.ModAlt, false}, {"O", key.ModCtrl | key.ModAlt, false},
	} {
		if got := a.Shortcut(c.letter, c.mods, false); got != c.want {
			t.Errorf("%s %v: %v, want %v", c.letter, c.mods, got, c.want)
		}
	}

	lv := a.Build().BaseLv
	a.Edit(func(b *calc.Build) { b.BaseLv-- })
	h.waitReady()
	a.Shortcut("Z", key.ModCtrl, true)
	h.frame()
	h.waitReady()
	if got := a.Build().BaseLv; got != lv {
		t.Errorf("Ctrl+Z: base level %d, want %d back", got, lv)
	}

	a.Shortcut("O", key.ModAlt, true)
	h.frame()
	if a.shell.cur != a.wOptimize {
		t.Error("Alt+O did not show the optimizer")
	}

	a.Shortcut("S", key.ModCtrl, true)
	h.frame()
	if a.modal == nil {
		t.Error("Ctrl+S did not ask the build's name")
	}
}
