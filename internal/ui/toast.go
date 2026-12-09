package ui

import (
	"image"
	"time"

	"gioui.org/op"
)

// A toast: a short green notice over the page, above the footer, that goes
// away by itself ("Passo 5 adicionado ao ciclo: ...").

// toastFor is how long a toast stays.
const toastFor = 2500 * time.Millisecond

type toastState struct {
	msg string
	at  time.Time // when it was asked for; zero until its first frame
}

// colToast is the toast's green, light and dark theme alike.
var colToast = rgb(0x2e7d32)

// Toast shows msg in a green notice for a moment, replacing the one shown.
// It runs on the frame's goroutine (an event handler).
func (a *App) Toast(msg string) {
	a.toast = toastState{msg: msg}
}

// layoutToast draws the toast over everything, centered above the footer.
func (a *App) layoutToast(gtx C) {
	t := &a.toast
	if t.msg == "" {
		return
	}
	if t.at.IsZero() {
		t.at = gtx.Now
	}
	end := t.at.Add(toastFor)
	if !gtx.Now.Before(end) {
		*t = toastState{}
		return
	}
	gtx.Execute(op.InvalidateCmd{At: end})
	size := gtx.Constraints.Max
	g := gtx
	g.Constraints.Min = image.Point{}
	g.Constraints.Max.X = min(size.X-gtx.Dp(40), gtx.Dp(520))
	m := op.Record(gtx.Ops)
	d := Box{Bg: colToast, Line: colToast, Radius: 4, Pad: Inset(8, 16, 8, 16)}.Layout(g, func(gtx C) D {
		return B(a.Th, t.msg).C(rgb(0xffffff)).Wrapping().W()(gtx)
	})
	call := m.Stop()
	x := (size.X - d.Size.X) / 2
	y := size.Y - gtx.Dp(44) - gtx.Dp(16) - d.Size.Y // above the footer
	defer op.Offset(image.Pt(x, max(0, y))).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}
