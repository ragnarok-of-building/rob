package ui

import (
	"testing"
	"time"

	"gioui.org/io/key"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/view"
)

// waitCompare draws frames until the comparison is computed.
func (h *harness) waitCompare() {
	h.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		h.frame()
		h.a.mu.Lock()
		ready, dirty := h.a.ecmp.ready, h.a.ecmp.dirty
		h.a.mu.Unlock()
		if ready && !dirty {
			time.Sleep(50 * time.Millisecond)
			h.frame()
			h.a.mu.Lock()
			still := !h.a.ecmp.dirty
			h.a.mu.Unlock()
			if still {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	h.t.Fatal("the comparison never computed")
}

func TestEquipmentComparison(t *testing.T) {
	h := newHarness(t)
	a := h.a
	a.Edit(func(b *calc.Build) {
		b.Job = 4252
		if b.Equip == nil {
			b.Equip = map[string]calc.Equip{}
		}
		b.Equip[calc.Weapon] = calc.Equip{Item: 1201, Refine: 9} // Faca
	})
	h.waitReady()
	before := a.Build()

	// Put the lower headgear in comparison and pick an item in its editor.
	a.openCompare(calc.HeadLow)
	if !a.slot.cmp || a.slot.key != calc.HeadLow {
		t.Fatalf("editor on %q (comparison %v), want the lower headgear's comparison", a.slot.key, a.slot.cmp)
	}
	a.editSet(a.V.Swap(a.editBuild(), calc.HeadLow, 410706, -1)) // Bebê Lobo
	if got := a.Build().Equip[calc.HeadLow].Item; got != before.Equip[calc.HeadLow].Item {
		t.Fatalf("the build changed: lower headgear %d", got)
	}
	h.waitCompare()
	cv, ok := a.compareView()
	if !ok || cv.Build.Equip[calc.HeadLow].Item != 410706 {
		t.Fatalf("comparison lower headgear %d (ready %v), want 410706", cv.Build.Equip[calc.HeadLow].Item, ok)
	}

	// The build's other changes count in the comparison too.
	a.Edit(func(b *calc.Build) { b.Stats[0] = 99 })
	h.waitReady()
	h.waitCompare()
	if cv, _ := a.compareView(); cv.Build.Stats[0] != 99 {
		t.Fatalf("comparison STR %d, want the build's 99", cv.Build.Stats[0])
	}

	// Aplicar equips it, and Ctrl+Z takes it back off.
	a.applyCompare()
	h.waitReady()
	if got := a.Build().Equip[calc.HeadLow].Item; got != 410706 {
		t.Fatalf("after Aplicar the lower headgear is %d", got)
	}
	if len(a.ecmp.open) != 0 || a.slot.cmp {
		t.Fatal("the comparison stayed open after Aplicar")
	}
	h.frame()
	h.router.Queue(key.Event{Name: "Z", Modifiers: key.ModShortcut, State: key.Press})
	h.frame()
	h.frame()
	h.waitReady()
	if got := a.Build().Equip[calc.HeadLow].Item; got != before.Equip[calc.HeadLow].Item {
		t.Fatalf("Ctrl+Z left the lower headgear %d", got)
	}

	// Two slots, then one taken out, then Limpar.
	a.openCompare(calc.HeadLow)
	a.editSet(a.V.Swap(a.editBuild(), calc.HeadLow, 410706, -1))
	a.openCompare(calc.Shoes)
	a.editSet(a.V.Swap(a.editBuild(), calc.Shoes, 2402, -1)) // Sandálias [1]
	if len(a.ecmp.over) != 2 {
		t.Fatalf("%d slots differ, want 2: %v", len(a.ecmp.over), a.ecmp.over)
	}
	a.closeCompare(calc.Shoes)
	if a.comparing(calc.Shoes) || a.ecmp.over[calc.Shoes] != nil || !a.comparing(calc.HeadLow) {
		t.Fatalf("after closing the shoes: open %v, over %v", a.ecmp.open, a.ecmp.over)
	}
	a.clearCompare()
	if len(a.ecmp.open) != 0 || len(a.ecmp.over) != 0 {
		t.Fatal("Limpar left a comparison")
	}
	if _, ok := a.compareView(); ok {
		t.Fatal("a comparison is still shown after Limpar")
	}
}

func TestGainText(t *testing.T) {
	for _, c := range []struct {
		now, other float64
		lang, want string
	}{
		{613, 655, "pt", "▲ +6,9%"},
		{613, 590, "pt", "▼ −3,8%"},
		{613, 655, "en", "▲ +6.9%"},
		{613, 613, "pt", "="},
	} {
		if got := gainText(c.now, c.other, c.lang); got != c.want {
			t.Errorf("gainText(%v, %v, %s) = %q, want %q", c.now, c.other, c.lang, got, c.want)
		}
	}
	if betterColor(10, 5, true) != ColUp || betterColor(10, 5, false) != ColDown || betterColor(3, 3, false) != ColText {
		t.Error("betterColor picks the wrong side")
	}
}

// TestComparePieceGains: with two slots in comparison each shows its own
// damage change, measured again when the build changes (no target: none).
func TestComparePieceGains(t *testing.T) {
	h := newHarness(t)
	a := h.a
	a.Edit(func(b *calc.Build) {
		b.Job = 4252
		if b.Equip == nil {
			b.Equip = map[string]calc.Equip{}
		}
		b.Equip[calc.Weapon] = calc.Equip{Item: 1201, Refine: 9} // Faca
		b.Target = 1002
	})
	h.waitReady()
	a.openCompare(calc.Weapon)
	a.editSet(a.V.Swap(a.editBuild(), calc.Weapon, 1202, -1)) // another dagger
	if a.pieceGains() != nil {
		t.Error("gains with one slot")
	}
	a.openCompare(calc.Shoes)
	a.editSet(a.V.Swap(a.editBuild(), calc.Shoes, 2402, -1))
	g := a.pieceGains()
	if _, ok := g[calc.Weapon]; !ok {
		t.Fatalf("gains %v", g)
	}
	if _, ok := g[calc.Shoes]; !ok {
		t.Fatalf("gains %v", g)
	}
	a.Edit(func(b *calc.Build) { b.Target = 0 })
	h.waitReady()
	if g := a.pieceGains(); g != nil {
		t.Errorf("gains without a target: %v", g)
	}
}

// TestSwapCompare: ⇅ trades the slot's piece between the build and the
// comparison, back and forth, and leaves the other slots alone.
func TestSwapCompare(t *testing.T) {
	h := newHarness(t)
	a := h.a
	a.Edit(func(b *calc.Build) {
		b.Job = 4252
		b.Equip = map[string]calc.Equip{calc.HeadLow: {Item: 420003}, calc.Weapon: {Item: 1201, Refine: 9}, calc.Shield: {Item: 2102, Refine: 5}}
	})
	h.waitReady()
	start := a.Build()
	if start.Equip[calc.Shield].Item != 2102 {
		t.Fatalf("no shield: %v", start.Equip)
	}
	a.openCompare(calc.HeadLow)
	if a.canSwap(calc.HeadLow) {
		t.Error("⇅ before an item is chosen")
	}
	a.editSet(a.V.Swap(a.editBuild(), calc.HeadLow, 410706, -1))
	a.openCompare(calc.Shoes)
	a.editSet(a.V.Swap(a.editBuild(), calc.Shoes, 2402, -1))
	// A two-handed sword, which empties the shield's slot.
	a.openCompare(calc.Weapon)
	a.editSet(a.V.Swap(a.editBuild(), calc.Weapon, 1151, -1))
	check := func(when string, build, comp map[string]int) {
		t.Helper()
		h.waitReady()
		h.waitCompare()
		b, cb := a.Build(), a.compareBuild()
		for k, id := range build {
			if b.Equip[k].Item != id {
				t.Errorf("%s: build %s = %d, want %d", when, k, b.Equip[k].Item, id)
			}
		}
		for k, id := range comp {
			if cb.Equip[k].Item != id {
				t.Errorf("%s: comparison %s = %d, want %d", when, k, cb.Equip[k].Item, id)
			}
		}
	}
	a.swapCompare(calc.HeadLow)
	check("headgear", map[string]int{calc.HeadLow: 410706, calc.Shoes: 0, calc.Weapon: 1201, calc.Shield: 2102},
		map[string]int{calc.HeadLow: 420003, calc.Shoes: 2402, calc.Weapon: 1151, calc.Shield: 0})
	a.swapCompare(calc.Weapon)
	check("weapon", map[string]int{calc.HeadLow: 410706, calc.Shoes: 0, calc.Weapon: 1151, calc.Shield: 0},
		map[string]int{calc.HeadLow: 420003, calc.Shoes: 2402, calc.Weapon: 1201, calc.Shield: 2102})
	a.swapCompare(calc.Weapon)
	a.swapCompare(calc.HeadLow)
	check("back", map[string]int{calc.HeadLow: 420003, calc.Shoes: 0, calc.Weapon: 1201, calc.Shield: 2102},
		map[string]int{calc.HeadLow: 410706, calc.Shoes: 2402, calc.Weapon: 1151, calc.Shield: 0})
	if b := a.Build(); b.Equip[calc.Weapon].Refine != 9 || b.Equip[calc.Shield].Refine != 5 {
		t.Errorf("refines lost: %v", b.Equip)
	}
}

// TestAutocastDiff: what the comparison gains and loses in automatic casts.
func TestAutocastDiff(t *testing.T) {
	meteor := view.Autocast{Name: "Chuva de Meteoros", Lv: 7, Rate: .15}
	orbs := view.Autocast{Name: "Invocação do Abismo", Lv: 5, Rate: .14, Limited: true}
	souls := view.Autocast{Name: "Espíritos Anciões", Lv: 10, Rate: .05}
	fast, second := orbs, meteor
	fast.Rate, second.Rate = .13, .07
	gained, lost := autocastDiff([]view.Autocast{orbs, meteor}, []view.Autocast{fast, meteor, second, souls})
	if len(gained) != 2 || gained[0] != second || gained[1] != souls || lost[0] || lost[1] {
		t.Errorf("gained %+v, lost %v", gained, lost)
	}
	gained, lost = autocastDiff([]view.Autocast{orbs, souls}, []view.Autocast{orbs})
	if len(gained) != 0 || lost[0] || !lost[1] {
		t.Errorf("gained %+v, lost %v", gained, lost)
	}
}

// TestSwapOneSlot: with several slots in comparison ⇅ changes only its own,
// also when the neighbour slot is empty in the build or the comparison.
func TestSwapOneSlot(t *testing.T) {
	h := newHarness(t)
	a := h.a
	const loki, seal, cd, mask = 410233, 420213, 420003, 436031 // the mask takes the middle and lower slots
	mid, low, wpn, shd := calc.HeadMid, calc.HeadLow, calc.Weapon, calc.Shield
	type set map[string]int
	for _, x := range []struct {
		name        string
		build, comp set
		swap        string
		wantB       set
		wantC       set
	}{
		{"neighbour empty in the build", set{low: seal}, set{mid: loki, low: cd}, low, set{mid: 0, low: cd}, set{mid: loki, low: seal}},
		{"slot empty in the build", set{low: seal}, set{mid: loki, low: cd}, mid, set{mid: loki, low: seal}, set{mid: 0, low: cd}},
		{"both slots empty in the build", set{}, set{mid: loki, low: cd}, low, set{mid: 0, low: cd}, set{mid: loki, low: 0}},
		{"weapon, no shield in the build", set{wpn: 1201}, set{wpn: 1202, shd: 2102}, wpn, set{wpn: 1202, shd: 0}, set{wpn: 1201, shd: 2102}},
		{"shield alone", set{wpn: 1201}, set{wpn: 1202, shd: 2102}, shd, set{wpn: 1201, shd: 2102}, set{wpn: 1202, shd: 0}},
		{"accessories", set{calc.AccLeft: 2977, calc.AccRight: 2978}, set{calc.AccLeft: 2978, calc.AccRight: 2977}, calc.AccLeft,
			set{calc.AccLeft: 2978, calc.AccRight: 2978}, set{calc.AccLeft: 2977, calc.AccRight: 2977}},
		{"a mask of two slots", set{mid: loki, low: seal}, set{low: mask}, low, set{mid: mask, low: mask}, set{mid: loki, low: seal}},
	} {
		a.clearCompare()
		a.Edit(func(b *calc.Build) {
			b.Job, b.BaseLv = 4260, 250
			b.Equip = map[string]calc.Equip{}
			for k, id := range x.build {
				b.Equip[k] = calc.Equip{Item: id}
			}
		})
		h.waitReady()
		for _, k := range calc.Slots {
			if id := x.comp[k]; id != 0 {
				a.openCompare(k)
				a.editSet(a.V.Swap(a.editBuild(), k, id, -1))
			}
		}
		check := func(when string, wb, wc set) {
			t.Helper()
			h.waitReady()
			h.waitCompare()
			b, cb := a.Build(), a.compareBuild()
			for k, id := range wb {
				if b.Equip[k].Item != id {
					t.Errorf("%s, %s: build %s = %d, want %d", x.name, when, k, b.Equip[k].Item, id)
				}
			}
			for k, id := range wc {
				if cb.Equip[k].Item != id {
					t.Errorf("%s, %s: comparison %s = %d, want %d", x.name, when, k, cb.Equip[k].Item, id)
				}
			}
		}
		before := a.compareBuild()
		a.swapCompare(x.swap)
		check("swapped", x.wantB, x.wantC)
		if !a.canSwap(x.swap) {
			t.Errorf("%s: no way back", x.name)
		}
		a.swapCompare(x.swap)
		back := set{}
		for k := range x.wantC {
			back[k] = before.Equip[k].Item
		}
		check("back", x.build, back)
	}
	// The mask's other slot shows as compared too, and goes with it.
	if got := a.compared(); len(got) != 2 {
		t.Errorf("compared %v, want the lower and middle slots", got)
	}
	a.openCompare(calc.Shoes)
	a.closeCompare(low)
	if a.differs(mid) || a.differs(low) {
		t.Errorf("the mask stayed in the comparison: %v", a.ecmp.over)
	}
}
