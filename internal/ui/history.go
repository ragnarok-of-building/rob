package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"ragnarok-of-building/internal/calc"
)

// historyShown is how many past changes the history list (Alt+V) offers.
const historyShown = 10

// historyState is the list of the last changes, opened by the clipboard
// button by the undo arrows or by Alt+V, like Windows' clipboard history.
type historyState struct {
	btn    widget.Clickable
	dd     Popup
	anchor Anchor
	rows   [historyShown]widget.Clickable
	// lines caches the changes' texts for the history as it was at rev.
	lines []string
	rev   int
	lang  string
	// near is where the list opens while the anchor is unknown (desk
	// coordinates of its top-right corner).
	near image.Point
}

// UndoTo goes back n changes at once: the build as it was before the nth
// last change. Ctrl+Y takes them again one by one.
func (a *App) UndoTo(n int) {
	a.mu.Lock()
	h := &a.hist
	k := len(h.undo)
	if n < 1 || n > k {
		a.mu.Unlock()
		return
	}
	target := h.undo[k-n]
	// Redo takes the newest last: the current build, then the ones between.
	h.redo = append(h.redo, a.b.Clone())
	for i := k - 1; i > k-n; i-- {
		h.redo = append(h.redo, h.undo[i])
	}
	h.undo = h.undo[:k-n]
	h.step = true
	a.mu.Unlock()
	a.SetBuild(target)
	a.mu.Lock()
	a.hist.step = false
	a.mu.Unlock()
	if n == 1 {
		a.Say(a.T("Mudança desfeita."), false)
	} else {
		a.Say(fmt.Sprintf(a.T("Voltou %d mudanças."), n), false)
	}
	if a.wSlot.Open && a.slot.key != "" { // the editor may show an item that left
		a.slot.card, a.slot.bestOn = -1, false
		a.search(0)
	}
}

// historyLines are the last changes, newest first: what each one did.
func (a *App) historyLines() []string {
	s := &a.hlist
	a.mu.Lock()
	rev, cur := a.rev, a.b.Clone()
	past := a.hist.undo[max(0, len(a.hist.undo)-historyShown):]
	past = append([]calc.Build(nil), past...)
	a.mu.Unlock()
	if s.lines != nil && s.rev == rev && s.lang == a.Lang {
		return s.lines
	}
	lines := make([]string, 0, len(past))
	next := cur
	for i := len(past) - 1; i >= 0; i-- {
		lines = append(lines, a.V.ChangeText(past[i], next, a.Lang))
		next = past[i]
	}
	s.lines, s.rev, s.lang = lines, rev, a.Lang
	return lines
}

// toggleHistory opens or closes the history list.
func (a *App) toggleHistory() {
	if a.Desk.PopupOpen(&a.hlist.dd) {
		a.Desk.ClosePopup()
		return
	}
	a.hlist.lines = nil
	a.hlist.dd.Content = a.historyList
	a.Desk.OpenPopup(&a.hlist.dd)
}

// historyButton is the clipboard button by the undo arrows.
func (a *App) historyButton(gtx C) D {
	s := &a.hlist
	if s.btn.Clicked(gtx) {
		a.toggleHistory()
	}
	d := Button{MinWidth: 30}.Layout(gtx, a.Th, &s.btn)
	clipboardIcon(gtx, d.Size, ColTitleText)
	if s.btn.Hovered() {
		a.Desk.ShowTip(func(gtx C) D { return TipBox(gtx, T(a.Th, a.T("Histórico de mudanças (Alt+V)")).W()) })
	}
	s.anchor.Track(gtx, a.Desk, d.Size)
	s.dd.Width = gtx.Dp(320)
	if s.anchor.Origin != (image.Point{}) {
		s.dd.At = s.anchor.Origin.Add(image.Pt(d.Size.X-s.dd.Width, d.Size.Y+gtx.Dp(2)))
	} else {
		s.dd.At = s.near.Sub(image.Pt(s.dd.Width, 0))
	}
	s.dd.Content = a.historyList
	return d
}

// historyList is the popup: now, then the last changes; a click goes back
// to before that one.
func (a *App) historyList(gtx C) D {
	th, s := a.Th, &a.hlist
	lines := a.historyLines()
	for i := range lines {
		if s.rows[i].Clicked(gtx) {
			a.Desk.ClosePopup()
			a.UndoTo(i + 1)
			return D{}
		}
	}
	ws := []layout.Widget{
		B(th, a.T("Histórico de mudanças")).C(ColTitleText).W(),
		T(th, a.T("Clique para voltar o build até antes da mudança. Ctrl+Y refaz.")).Sz(SmallText).C(ColMuted).Wrapping().W(),
		Gap(0, 2),
		func(gtx C) D {
			return Inset(2, 6, 2, 6).Layout(gtx, Row(6, dot(ColUp, 7), B(th, a.T("Agora")).C(ColUp).W()))
		},
	}
	if len(lines) == 0 {
		ws = append(ws, func(gtx C) D {
			return Inset(2, 6, 2, 6).Layout(gtx, T(th, a.T("Nenhuma mudança ainda.")).C(ColMuted).W())
		})
	}
	for i, l := range lines {
		ws = append(ws, func(gtx C) D {
			cl := &s.rows[i]
			return cl.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				m := op.Record(gtx.Ops)
				d := Inset(3, 6, 3, 6).Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							return Fixed(18, T(th, fmt.Sprint(i+1)).Sz(SmallText).C(ColMuted).W())(gtx)
						}),
						layout.Flexed(1, T(th, l).Lines(1).W()),
					)
				})
				call := m.Stop()
				if cl.Hovered() {
					FillRound(gtx, image.Rectangle{Max: d.Size}, ColSelect, 3, 3, 3, 3)
				}
				call.Add(gtx.Ops)
				pointerCursor(gtx, d.Size)
				return d
			})
		})
	}
	return Inset(6, 6, 6, 6).Layout(gtx, Col(2, ws...))
}

// clipboardIcon draws a clipboard in the middle of box: the board, its
// clip at the top and two lines of text.
func clipboardIcon(gtx C, box image.Point, c color.NRGBA) {
	w, h := gtx.Dp(10), gtx.Dp(12)
	x, y := (box.X-w)/2, (box.Y-h)/2+gtx.Dp(1)
	px := max(1, gtx.Dp(1))
	Border(gtx, image.Rect(x, y, x+w, y+h), c, px, px)
	cw := gtx.Dp(5)
	cx := x + (w-cw)/2
	Fill(gtx, image.Rect(cx, y-gtx.Dp(2), cx+cw, y+gtx.Dp(2)), c)
	for i := range 2 {
		ly := y + gtx.Dp(5) + i*gtx.Dp(3)
		Fill(gtx, image.Rect(x+gtx.Dp(2), ly, x+w-gtx.Dp(2), ly+px), c)
	}
}
