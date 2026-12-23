package ui

import (
	"maps"
	"slices"
	"strconv"

	"gioui.org/layout"

	"ragnarok-of-building/internal/calc"
)

// partsRow is how many hits of each kind of the skill reach the target
// ("Quedas 3 Explosões 6"), each a number to change; nil when the skill has
// nothing to pick. in keeps the boxes between frames.
func (a *App) partsRow(skill int, parts []calc.PartHits, in *[]NumInput) layout.Widget {
	th := a.Th
	for len(*in) < len(parts) {
		*in = append(*in, NumInput{})
	}
	var ws []layout.Widget
	for i, p := range parts {
		if p.Max <= 1 {
			continue // always hits
		}
		i, p := i, p
		ws = append(ws, T(th, a.T(p.Name)).Sz(SmallText).C(ColLabel).W(), func(gtx C) D {
			dd, x, ok := (*in)[i].Layout(gtx, th, p.N, 28)
			if ok {
				a.setLanded(skill, parts, i, x)
			}
			return dd
		}, T(th, "/ "+strconv.Itoa(p.Max)).Sz(SmallText).C(ColMuted).W())
	}
	if ws == nil {
		return nil
	}
	return Row(4, ws...)
}

// setLanded sets how many hits of the skill's part i count. At least one
// hit always lands: a pick that leaves none is not taken.
func (a *App) setLanded(skill int, parts []calc.PartHits, i, n int) {
	hits, sum := make([]int, len(parts)), 0
	for j, p := range parts {
		hits[j] = p.N
		if j == i {
			hits[j] = min(max(n, 0), p.Max)
		}
		sum += hits[j]
	}
	if sum == 0 {
		return
	}
	a.Edit(func(b *calc.Build) {
		b.Landed = maps.Clone(b.Landed) // the view still holds the old one
		if b.Landed == nil {
			b.Landed = map[int][]int{}
		}
		b.Landed[skill] = slices.Clone(hits)
	})
}
