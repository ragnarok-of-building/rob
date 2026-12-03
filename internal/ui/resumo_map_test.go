package ui

import (
	"image"
	"testing"
	"time"

	"ragnarok-of-building/internal/calc"
)

// The Mapa tab opens on the target's map, lists its monsters in the
// background, and a click on one makes it the target, back on the Alvo tab.
func TestResumoMapTab(t *testing.T) {
	h := newHarness(t)
	a := h.a
	if a.V.MapOfTarget(21539) == "" {
		t.Skip("catalog without maps")
	}
	a.Edit(func(b *calc.Build) { b.Target = 21539 }) // Discarded Intermediate Rgan
	h.waitReady()
	a.mapTab.tab = tabMapa
	deadline := time.Now().Add(20 * time.Second)
	var fresh bool
	for !fresh && time.Now().Before(deadline) {
		h.frame()
		_, fresh = a.mapView()
		time.Sleep(10 * time.Millisecond)
	}
	mv, _ := a.mapView()
	if mv == nil || mv.Code != "jor_ab02" || len(mv.Rows) != 5 {
		t.Fatalf("map view: %+v", mv)
	}
	h.frame()
	other := 0
	for _, r := range mv.Rows {
		if !r.IsTarget {
			other = r.ID
			break
		}
	}
	a.mapTab.rows[other].Click()
	h.frame()
	h.waitReady()
	if got := a.Build().Target; got != other {
		t.Errorf("target %d after the click, want %d", got, other)
	}
	if a.mapTab.tab != tabAlvo || a.mapTab.code != "jor_ab02" {
		t.Errorf("tab %d, map %q: want the Alvo tab, still on jor_ab02", a.mapTab.tab, a.mapTab.code)
	}
}

// A monster sprite fits its box: a big one shrunk, keeping its shape; a
// small one doubled; one in between left as the client draws it.
func TestFitSprite(t *testing.T) {
	for _, c := range []struct{ w, h, px, ww, wh int }{
		{266, 278, 44, 42, 44}, // an MVP
		{20, 18, 56, 40, 36},   // a Poring in the Alvo tab
		{30, 40, 44, 30, 40},
	} {
		src := image.NewNRGBA(image.Rect(0, 0, c.w, c.h))
		got := fitSprite(src, c.px).Bounds().Size()
		if got != image.Pt(c.ww, c.wh) {
			t.Errorf("%dx%d in %d: %v, want %dx%d", c.w, c.h, c.px, got, c.ww, c.wh)
		}
	}
}

// With a piece in comparison the Mapa tab also lists the map for the
// compared build, and can sort by the gain.
func TestResumoMapCompare(t *testing.T) {
	h := newHarness(t)
	a := h.a
	if a.V.MapOfTarget(21539) == "" {
		t.Skip("catalog without maps")
	}
	a.Edit(func(b *calc.Build) {
		b.Target = 21539
		if b.Equip == nil {
			b.Equip = map[string]calc.Equip{}
		}
		b.Equip[calc.Weapon] = calc.Equip{Item: 1201} // Faca
	})
	h.waitReady()
	a.openCompare(calc.Weapon)
	a.editSet(a.V.SwapAt(a.editBuild(), calc.Weapon, 1201, 10, 0))
	a.mapTab.tab = tabMapa
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		h.frame()
		_, fresh := a.mapView()
		cv, cfresh := a.mapCompare()
		if fresh && cfresh && cv != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mv, _ := a.mapView()
	cv, _ := a.mapCompare()
	if mv == nil || cv == nil || cv.Code != mv.Code || len(cv.Rows) != len(mv.Rows) {
		t.Fatalf("map %+v, compared %+v", mv, cv)
	}
	a.mapTab.sorts[3].Click() // Ganho
	h.frame()
	if a.mapTab.sortBy != "gain" {
		t.Errorf("sort %q after Ganho", a.mapTab.sortBy)
	}
	// Taken out of comparison: no compared list, and Ganho falls back.
	a.ecmp.open, a.ecmp.over = nil, nil
	a.markCompare()
	h.frame()
	if cv, _ := a.mapCompare(); cv != nil {
		t.Error("compared list without a comparison")
	}
}
