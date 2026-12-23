package ui

import (
	"fmt"
	"image"
	"reflect"
	"slices"
	"strings"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/view"
)

// ---- Comparação no equipamento (Comparação v2) ----
//
// Any slot of the equipment window can open a comparison slot under it
// (↔). What the comparison slots hold goes on a copy of the build, all of
// them at once (so sets count), and the Resumo shows the build's damage
// next to that copy's. The comparison is kept as what differs from the
// build, slot by slot, so the build's other changes (stats, buffs, the
// target) count on both sides. It is not saved with the build.

type cmpState struct {
	open []string               // slots in comparison, in the order opened
	over map[string]*calc.Equip // what the comparison has there (nil: empty)
	// phase, when set, is the server phase the comparison is on (the
	// Resumo's phase comparison: the build on another phase).
	phase *string

	btn          map[string]*widget.Clickable // ↔ of each slot
	swap         map[string]*widget.Clickable // ⇅ of each slot in comparison
	pick, remove map[string]*widget.Clickable // a comparison slot, its ×
	apply, clear widget.Clickable
	at           map[string]*Anchor // where each comparison slot is (the editor drops under it)

	// The comparison computed (guarded by App.mu).
	seq  int
	key  string // build + comparison it was computed for
	view view.BuildView
	// Each piece alone: its damage change, measured on the window's
	// goroutine when the build or the comparison changed (gainsAt).
	gains   map[string]view.PieceGain
	gainsAt string
	ver     int // bumped by every change to the comparison
	ready   bool
	dirty   bool // the build or the comparison changed since
}

func clickable(m *map[string]*widget.Clickable, key string) *widget.Clickable {
	if *m == nil {
		*m = map[string]*widget.Clickable{}
	}
	c, ok := (*m)[key]
	if !ok {
		c = new(widget.Clickable)
		(*m)[key] = c
	}
	return c
}

// comparing reports whether a slot is in comparison.
func (a *App) comparing(slot string) bool { return slices.Contains(a.ecmp.open, slot) }

// compareBuild is the build with the comparison's pieces on, on the
// comparison's phase.
func (a *App) compareBuild() calc.Build {
	nb := a.V.Overlay(a.Build(), a.ecmp.over)
	if p := a.ecmp.phase; p != nil {
		nb = a.V.OnPhase(nb, *p)
	}
	return nb
}

// compareOn reports whether anything is in comparison (slots or a phase).
func (a *App) compareOn() bool { return len(a.ecmp.open) > 0 || a.ecmp.phase != nil }

// openCompare puts a slot in comparison and opens its piece in the slot
// editor.
func (a *App) openCompare(slot string) {
	if !a.comparing(slot) {
		a.ecmp.open = append(a.ecmp.open, slot)
	}
	a.markCompare()
	a.openSlot(slot)
	a.slot.cmp = true
	a.search(0)
}

// closeCompare takes a slot out of the comparison (with what its piece
// changed elsewhere: the shield a two-handed weapon left out).
func (a *App) closeCompare(slot string) {
	s := &a.ecmp
	s.open = slices.DeleteFunc(s.open, func(k string) bool { return k == slot })
	if len(s.open) == 0 {
		phase := s.phase // the phase comparison goes on
		a.clearCompare()
		if phase != nil {
			s.phase = phase
			a.markCompare()
		}
		return
	}
	delete(s.over, slot)
	for k, e := range s.over { // changed by the piece taken out (a shield, a headgear's other slot)
		if !a.comparing(k) && (e == nil || sameGroup(k, slot)) {
			delete(s.over, k)
		}
	}
	if a.slot.cmp && a.slot.key == slot {
		a.slot.cmp = false
		a.equipDone()
	}
	a.markCompare()
}

// clearCompare ends the comparison.
func (a *App) clearCompare() {
	s := &a.ecmp
	s.open, s.over, s.phase = nil, nil, nil
	if a.slot.cmp {
		a.slot.cmp = false
		a.equipDone()
	}
	a.mu.Lock()
	s.ready, s.key = false, ""
	a.mu.Unlock()
}

// applyCompare equips the comparison (Ctrl+Z undoes it).
func (a *App) applyCompare() {
	nb := a.compareBuild()
	a.clearCompare()
	a.SetBuild(nb)
	a.Say(a.T("Comparação aplicada."), false)
}

// differs reports whether the comparison has something else in the slot
// than the build.
func (a *App) differs(slot string) bool {
	e, ok := a.ecmp.over[slot]
	if !ok {
		return false
	}
	be, bok := a.Build().Equip[slot]
	if e == nil {
		return bok
	}
	return !bok || !reflect.DeepEqual(*e, be)
}

// compared lists the slots in comparison and, after them, the ones their
// pieces change too: the other slots an item covers, or what it takes out.
func (a *App) compared() []string {
	out := slices.Clone(a.ecmp.open)
	for _, slot := range calc.Slots {
		if !a.comparing(slot) && a.differs(slot) {
			out = append(out, slot)
		}
	}
	return out
}

// canSwap reports whether a slot in comparison has a piece to swap. Not a
// shield the comparison's two-handed weapon takes out: it goes with the
// weapon.
func (a *App) canSwap(slot string) bool {
	if !a.comparing(slot) || !a.differs(slot) {
		return false
	}
	if w := a.ecmp.over[calc.Weapon]; slot == calc.Shield && a.ecmp.over[slot] == nil && w != nil && a.covers(*w, slot) {
		return false
	}
	return true
}

// covers reports whether a piece takes the slot besides its own: a headgear
// of several slots, a two-handed weapon.
func (a *App) covers(e calc.Equip, slot string) bool {
	it := a.V.Catalog().Items[e.Item]
	if it == nil {
		return false
	}
	if slot == calc.Weapon || slot == calc.Shield {
		return it.HasLocation("Both_Hand")
	}
	return it.HasLocation(slot)
}

// swapCompare trades one slot's piece between the build and the comparison:
// the comparison's is equipped (Ctrl+Z undoes it) and the build's takes its
// place in the comparison. The other slots stay as they are, except those
// one of the two pieces covers, which cannot be split from it.
func (a *App) swapCompare(slot string) {
	if !a.canSwap(slot) {
		return
	}
	nb, nc := a.V.Overlay(a.Build(), nil), a.V.Overlay(a.Build(), a.ecmp.over)
	trade := []string{slot}
	for i := 0; i < len(trade); i++ { // grows with what the pieces cover
		be, ce := nb.Equip[trade[i]], nc.Equip[trade[i]]
		for _, k := range calc.Slots {
			if sameGroup(k, slot) && !slices.Contains(trade, k) && (a.covers(be, k) || a.covers(ce, k)) {
				trade = append(trade, k)
			}
		}
	}
	for _, k := range trade {
		x, okx := nb.Equip[k]
		y, oky := nc.Equip[k]
		delete(nb.Equip, k)
		delete(nc.Equip, k)
		if oky {
			nb.Equip[k] = y
		}
		if okx {
			nc.Equip[k] = x
		}
	}
	if a.wSlot.Open && a.slot.key == slot { // its editor shows the piece that left
		a.equipDone()
	}
	a.SetBuild(nb)
	a.setCompare(nc)
	a.Say(a.T("Itens trocados: o da comparação foi equipado."), false)
}

// sameGroup reports whether one piece can take both slots: the two hands,
// the headgears, the costume headgears.
func sameGroup(a, b string) bool {
	for _, g := range [][]string{{calc.Weapon, calc.Shield}, {calc.HeadTop, calc.HeadMid, calc.HeadLow}, {calc.CosTop, calc.CosMid, calc.CosLow}} {
		if slices.Contains(g, a) && slices.Contains(g, b) {
			return true
		}
	}
	return false
}

// setCompare takes a build the slot editor made from the comparison and
// keeps what differs from the build, slot by slot.
func (a *App) setCompare(nb calc.Build) {
	base := a.V.Overlay(a.Build(), nil)
	over := map[string]*calc.Equip{}
	for _, slot := range calc.Slots {
		e, ok := nb.Equip[slot]
		be, bok := base.Equip[slot]
		if ok == bok && (!ok || reflect.DeepEqual(e, be)) {
			continue
		}
		if !ok {
			over[slot] = nil
			continue
		}
		c := e
		over[slot] = &c
	}
	a.ecmp.over = over
	a.markCompare()
}

// markCompare asks for the comparison to be computed again.
func (a *App) markCompare() {
	a.ecmp.ver++
	a.mu.Lock()
	a.ecmp.dirty = true
	a.mu.Unlock()
	if a.Invalidate != nil {
		a.Invalidate()
	}
}

// refreshCompare computes the comparison in the background when the build
// or the comparison changed (called by each frame).
func (a *App) refreshCompare() {
	s := &a.ecmp
	a.mu.Lock()
	dirty := s.dirty
	s.dirty = false
	a.mu.Unlock()
	if !dirty || !a.compareOn() {
		return
	}
	cb := a.compareBuild()
	key := view.EncodeBuild(cb) + "|" + strings.Join(s.open, ",") // the slots too: each piece's gain
	a.mu.Lock()
	if key == s.key {
		a.mu.Unlock()
		return
	}
	s.seq++
	seq, lang := s.seq, a.Lang
	a.mu.Unlock()
	go func() {
		v := a.V.Build(cb, lang)
		a.mu.Lock()
		if seq == s.seq {
			s.view, s.key, s.ready = v, key, true
		}
		a.mu.Unlock()
		if a.Invalidate != nil {
			a.Invalidate()
		}
	}()
}

// compareView is the comparison's windows, once computed.
func (a *App) compareView() (view.BuildView, bool) {
	if !a.compareOn() {
		return view.BuildView{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.ecmp.view, a.ecmp.ready
}

// The slot editor works on the build, or on the comparison when it edits
// a comparison slot.

func (a *App) editView() view.BuildView {
	if a.slot.cmp {
		if v, ok := a.compareView(); ok {
			return v
		}
	}
	return a.View()
}

func (a *App) editBuild() calc.Build {
	if a.slot.cmp {
		return a.compareBuild()
	}
	return a.Build()
}

func (a *App) editSet(nb calc.Build) {
	if a.slot.cmp {
		a.setCompare(nb)
		return
	}
	a.SetBuild(nb)
}

// compareSlotNames are the labels of the slots in comparison.
func (a *App) compareSlotNames(v view.BuildView) []string {
	var out []string
	for _, k := range a.compared() {
		_, label := a.slotView(v, k)
		out = append(out, a.T(label))
	}
	return out
}

// compareSummary is "↔ 2 slots em comparação", "↔ Prévia 260/55" or
// both.
func (a *App) compareSummary() string {
	var parts []string
	if p := a.ecmp.phase; p != nil {
		parts = append(parts, "↔ "+a.phaseShort(*p))
	}
	switch n := len(a.compared()); {
	case n == 1:
		parts = append(parts, "↔ "+a.T("1 slot em comparação"))
	case n > 1:
		parts = append(parts, fmt.Sprintf("↔ "+a.T("%d slots em comparação"), n))
	}
	return strings.Join(parts, " · ")
}

// equippedMsg is what the chat says when the slot editor puts an item on.
func (a *App) equippedMsg() string {
	if a.slot.cmp {
		return a.T("Peça da comparação escolhida.")
	}
	return a.T("Item equipado.")
}

// compareToggle is the ↔ button in a slot's corner: it puts the slot in
// comparison, or takes it out (amber while it is in).
func (a *App) compareToggle(gtx C, key string, under func() image.Point) D {
	cl := clickable(&a.ecmp.btn, key)
	on := a.comparing(key)
	if cl.Clicked(gtx) {
		if on {
			a.closeCompare(key)
		} else {
			pos := under()
			if len(a.ecmp.open) == 0 { // the bar shows up above the slots now
				pos.Y += gtx.Dp(compareBarH)
			}
			a.openCompare(key)
			a.wSlot.Pos, a.wSlot.Placed = pos, true
		}
		on = !on
	}
	d := cl.Layout(gtx, func(gtx C) D {
		sz := image.Pt(gtx.Dp(22), gtx.Dp(18))
		r := image.Rectangle{Max: sz}
		bg, line, fg := ColBtnB, ColListBorder, ColLabel
		switch {
		case on:
			bg, line, fg = ColCompareBg, ColCompare, ColCompare
		case cl.Hovered():
			bg = ColHover
		}
		FillRound(gtx, r, bg, 3, 3, 3, 3)
		Border(gtx, r, line, 1, 3)
		g := gtx
		g.Constraints = layout.Exact(sz)
		layout.Center.Layout(g, B(a.Th, "↔").C(fg).W())
		pointerCursor(gtx, sz)
		return D{Size: sz}
	})
	if cl.Hovered() {
		tip := a.T("Comparar outro item neste slot")
		if on {
			tip = a.T("Parar de comparar este slot")
		}
		a.Desk.ShowTip(func(gtx C) D { return TipBox(gtx, T(a.Th, tip).W()) })
	}
	return d
}

// swapButton is the ⇅ button beside the ↔ of a slot in comparison: it
// equips the comparison's piece and compares the one it replaces.
func (a *App) swapButton(gtx C, key string) D {
	cl := clickable(&a.ecmp.swap, key)
	if cl.Clicked(gtx) {
		a.swapCompare(key)
	}
	d := cl.Layout(gtx, func(gtx C) D {
		sz := image.Pt(gtx.Dp(22), gtx.Dp(18))
		r := image.Rectangle{Max: sz}
		bg := ColCompareBg
		if cl.Hovered() {
			bg = ColHover
		}
		FillRound(gtx, r, bg, 3, 3, 3, 3)
		Border(gtx, r, ColCompare, 1, 3)
		g := gtx
		g.Constraints = layout.Exact(sz)
		layout.Center.Layout(g, func(gtx C) D { return SwapArrows(gtx, ColCompare) })
		pointerCursor(gtx, sz)
		return D{Size: sz}
	})
	if cl.Hovered() {
		a.Desk.ShowTip(func(gtx C) D { return TipBox(gtx, T(a.Th, a.T("Trocar com o item em comparação")).W()) })
	}
	return d
}

// compareSlot is the comparison slot under a slot in comparison: what the
// comparison has there; a click edits it, × takes the slot out.
func (a *App) compareSlot(gtx C, key string) D {
	th := a.Th
	cv, ok := a.compareView()
	if !ok {
		cv = a.View()
	}
	sv, _ := a.slotView(cv, key)
	gain, hasGain := a.pieceGains()[key]
	cl := clickable(&a.ecmp.pick, key)
	rm := clickable(&a.ecmp.remove, key)
	if a.ecmp.at == nil {
		a.ecmp.at = map[string]*Anchor{}
	}
	at := a.ecmp.at[key]
	if at == nil {
		at = &Anchor{}
		a.ecmp.at[key] = at
	}
	h := gtx.Dp(equipSlotH)
	if rm.Clicked(gtx) {
		a.closeCompare(key)
		return D{}
	}
	if cl.Clicked(gtx) {
		a.openCompare(key)
		a.wSlot.Pos, a.wSlot.Placed = at.Origin.Add(image.Pt(0, h)), true
	}
	defer func() { at.Track(gtx, a.Desk, image.Pt(gtx.Constraints.Max.X, h)) }()
	w := gtx.Constraints.Max.X
	r := image.Rectangle{Max: image.Pt(w, h)}
	d := cl.Layout(gtx, func(gtx C) D {
		bg := ColCompareBg
		if cl.Hovered() || a.slot.cmp && a.slot.key == key && a.wSlot.Open {
			bg = ColHover
		}
		Fill(gtx, r, bg)
		DashedBorder(gtx, r, ColCompare, gtx.Dp(1), gtx.Dp(4))
		g := gtx
		g.Constraints = layout.Exact(image.Pt(w-gtx.Dp(30), h))
		st := op.Offset(image.Pt(gtx.Dp(4), 0)).Push(gtx.Ops)
		layout.Flex{Alignment: layout.Middle}.Layout(g,
			layout.Rigid(func(gtx C) D {
				if sv.Item == nil {
					sz := image.Pt(gtx.Dp(36), gtx.Dp(36))
					FillRound(gtx, image.Rectangle{Max: sz}, ColBodyAlt, 3, 3, 3, 3)
					return D{Size: sz}
				}
				return a.Icons.Art(gtx, sv.Item.ID, 36)
			}),
			layout.Rigid(Gap(5, 0)),
			layout.Flexed(1, func(gtx C) D {
				if sv.Item == nil {
					return T(th, a.T("Vazio na comparação")).C(ColMuted).Layout(gtx)
				}
				var names []string
				for _, c := range sv.Cards {
					if c != nil {
						names = append(names, c.Name)
					}
				}
				if len(names) == 0 {
					return T(th, itemTitle(sv.Item, sv.Refine, sv.Grade)).Lines(2).Wrapping().Layout(gtx)
				}
				return Col(1, T(th, itemTitle(sv.Item, sv.Refine, sv.Grade)).Lines(1).W(),
					T(th, strings.Join(names, " · ")).Sz(SmallText).C(ColCompare).Lines(1).W())(gtx)
			}),
			layout.Rigid(func(gtx C) D { // this piece alone: the damage it adds or takes
				if !hasGain {
					return D{}
				}
				col := ColMuted
				switch {
				case gain.Up:
					col = ColUp
				case gain.Down:
					col = ColDown
				}
				return Inset(0, 6, 0, 4).Layout(gtx, B(th, gain.Text).C(col).W())
			}),
		)
		st.Pop()
		pointerCursor(gtx, r.Max)
		return D{Size: r.Max}
	})
	if !a.comparing(key) { // changed by another slot's piece: it goes with that one
		return d
	}
	st := op.Offset(image.Pt(w-gtx.Dp(24), (h-gtx.Dp(18))/2)).Push(gtx.Ops)
	rm.Layout(gtx, func(gtx C) D {
		sz := image.Pt(gtx.Dp(20), gtx.Dp(18))
		g := gtx
		g.Constraints = layout.Exact(sz)
		layout.Center.Layout(g, B(th, "×").Sz(13).C(ColCompare).W())
		pointerCursor(gtx, sz)
		return D{Size: sz}
	})
	st.Pop()
	if rm.Hovered() {
		a.Desk.ShowTip(func(gtx C) D { return TipBox(gtx, T(th, a.T("Parar de comparar este slot")).W()) })
	} else if sv.Item != nil && cl.Hovered() {
		a.Desk.ShowTip(func(gtx C) D { return a.equippedTip(gtx, sv) })
	}
	return d
}

// pieceGains is what each piece of the comparison does to the damage on
// its own; nil with one slot (that is the Resumo's total). Measured again
// only when the build or the comparison changed.
func (a *App) pieceGains() map[string]view.PieceGain {
	s := &a.ecmp
	if len(s.open) < 2 {
		return nil
	}
	a.mu.Lock()
	at := fmt.Sprint(a.rev, " ", s.ver, " ", a.Lang)
	a.mu.Unlock()
	if at != s.gainsAt {
		s.gains = a.V.PieceGains(a.Build(), s.over, s.open, a.Lang)
		s.gainsAt = at
	}
	return s.gains
}

// compareBarH is the bar's height with its margin below.
const compareBarH = 32

// compareBar sits above the slots while any is in comparison.
func (a *App) compareBar(gtx C) D {
	th, s := a.Th, &a.ecmp
	if s.apply.Clicked(gtx) {
		a.applyCompare()
		return D{}
	}
	if s.clear.Clicked(gtx) {
		a.clearCompare()
		return D{}
	}
	return Box{Bg: ColCompareBg, Line: ColCompare, Radius: 3, Pad: Inset(4, 8, 4, 8)}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(B(th, a.compareSummary()).C(ColCompare).W()),
			layout.Rigid(Gap(8, 0)),
			layout.Flexed(1, func(gtx C) D {
				names := strings.Join(a.compareSlotNames(a.View()), ", ")
				if len(s.open) > 1 && a.Build().Target == 0 {
					names += " · " + a.T("escolha um alvo (Alt+D) para ver o dano de cada peça")
				}
				return T(th, names).C(ColMuted).Lines(1).Layout(gtx)
			}),
			layout.Rigid(func(gtx C) D { return Button{Label: a.T("Aplicar"), Bold: true}.Layout(gtx, th, &s.apply) }),
			layout.Rigid(Gap(4, 0)),
			layout.Rigid(func(gtx C) D { return Button{Label: a.T("Limpar") + " ×"}.Layout(gtx, th, &s.clear) }),
		)
	})
}

// compareFrom puts what nb changes in the equipment window's comparison
// (a set of Comparar conjuntos, an optimizer suggestion), replacing the
// comparison there was, and shows the equipment window. It reports
// whether anything differs from the build.
func (a *App) compareFrom(nb calc.Build) bool {
	a.clearCompare()
	a.setCompare(nb)
	for _, slot := range calc.Slots {
		if e, ok := a.ecmp.over[slot]; ok && e != nil {
			a.ecmp.open = append(a.ecmp.open, slot)
		}
	}
	if len(a.ecmp.open) == 0 {
		a.ecmp.over = nil
		a.Say(a.T("Isso já é o que a build usa."), false)
		return false
	}
	a.markCompare()
	a.shellSelect(a.wEquip)
	a.Say(a.T("Comparando no equipamento: veja o Resumo."), false)
	return true
}
