package ui

import (
	"image"
	"slices"

	"gioui.org/layout"
	"gioui.org/widget"

	"ragnarok-of-building/internal/edit"
	"ragnarok-of-building/internal/view"
)

// itemEffects is the Resumo's "Efeitos de itens": the effects the
// equipped items trigger (on attacking, on being hit, on using a skill),
// one button each that turns it on or off. They count on both sides of
// the equipment window's comparison, which sits on the build. The pieces
// in comparison bring theirs too, in the comparison's amber, so their
// damage can be seen before equipping them: they are turned on in the
// build as well (they count once the piece is on). Nothing to show
// without any.
func (a *App) itemEffects(v view.BuildView) layout.Widget {
	rows := v.Buffs.Items
	ncur := len(rows)
	if cv, ok := a.compareView(); ok {
		have := map[string]bool{}
		for _, it := range rows {
			have[it.Key] = true
		}
		rows = slices.Clip(rows)
		for _, it := range cv.Buffs.Items {
			if !have[it.Key] {
				rows = append(rows, it)
			}
		}
	}
	if len(rows) == 0 {
		return nil
	}
	th := a.Th
	if a.fxBtns == nil {
		a.fxBtns = map[string]*widget.Clickable{}
	}
	return func(gtx C) D {
		ws := []layout.Widget{
			Row(6, B(th, a.T("Efeitos de itens")).C(ColTitleText).W(),
				T(th, a.T("clique para ligar ou desligar")).Sz(SmallText).C(ColMuted).W()),
		}
		for i, it := range rows {
			it, cmp := it, i >= ncur
			cl := clickable(&a.fxBtns, it.Key)
			on := it.Value > 0
			if cl.Clicked(gtx) {
				val := 1
				if on {
					val = 0
				}
				a.SetBuild(edit.SetBuff(a.Build(), it.Key, val, nil))
			}
			ws = append(ws, func(gtx C) D {
				return cl.Layout(gtx, func(gtx C) D {
					bg, line, gives, tag := ColBodyAlt, ColListBorder, ColMuted, a.T("DESLIGADO")
					label := it.Label
					switch {
					case cmp:
						bg, line, gives = ColCompareBg, ColCompare, ColCompare
						if on {
							tag = a.T("LIGADO")
						}
						label = "↔ " + label
					case on:
						bg, line, gives, tag = ColHover, ColOn, ColUp, a.T("LIGADO")
					}
					if cl.Hovered() && cmp {
						a.Desk.ShowTip(func(gtx C) D {
							return TipBox(gtx, T(th, a.T("Efeito de uma peça em comparação: conta só na comparação até você aplicá-la")).W())
						})
					}
					d := Box{Bg: bg, Line: line, Radius: 3, Pad: Inset(3, 6, 3, 6)}.Layout(gtx, func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D { return a.Icons.Icon(gtx, view.ItemIcon(it.ItemID), 20) }),
							layout.Rigid(Gap(6, 0)),
							layout.Flexed(1, Row(6, T(th, label).Lines(1).W(), T(th, it.Gives).C(gives).Lines(1).W())),
							layout.Rigid(B(th, tag).Sz(TinyText).C(gives).W()),
						)
					})
					pointerCursor(gtx, image.Pt(d.Size.X, d.Size.Y))
					return d
				})
			})
		}
		return Col(3, ws...)(gtx)
	}
}
