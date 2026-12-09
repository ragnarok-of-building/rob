package ui

import (
	"image"

	"gioui.org/layout"
)

// Small drawings for "how to use" hints: a mouse with one button lit and a
// key cap.

// Mouse buttons for mouseIcon.
const (
	mouseLeft = iota
	mouseRight
)

// mouseIcon draws a mouse (10 × 15 dp) with the left or right button lit.
func mouseIcon(button int) layout.Widget {
	return func(gtx C) D {
		w, h := gtx.Dp(10), gtx.Dp(15)
		r := image.Rectangle{Max: image.Pt(w, h)}
		rad := gtx.Dp(5)
		FillRound(gtx, r, ColPanel, rad, rad, rad, rad)
		split := h * 2 / 5 // where the buttons end
		mid := w / 2
		lit := image.Rect(0, 0, mid, split)
		nw, ne := rad, 0
		if button == mouseRight {
			lit = image.Rect(mid, 0, w, split)
			nw, ne = 0, rad
		}
		FillRound(gtx, lit, ColLink, nw, ne, 0, 0)
		line := max(1, gtx.Dp(1))
		Fill(gtx, image.Rect(0, split, w, split+line), ColMuted)
		Fill(gtx, image.Rect(mid, 0, mid+line, split), ColMuted)
		Border(gtx, r, ColMuted, line, rad)
		return D{Size: r.Max}
	}
}

// keyCap draws a keyboard key with its name ("Shift").
func keyCap(th *Theme, name string) layout.Widget {
	return func(gtx C) D {
		return Box{Bg: ColPanel, Line: ColMuted, Radius: 3, Pad: Inset(0, 4, 1, 4)}.Layout(gtx,
			B(th, name).Sz(SmallText).C(ColText).W())
	}
}
