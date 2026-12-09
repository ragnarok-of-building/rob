package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/view"
)

// The Resumo's Mapa tab: the main attack against every monster of one map,
// next to the Alvo tab. It opens on the target's map; Trocar searches the
// others. The list is computed in the background, one Resumo per monster,
// whenever the build or the map changes while the tab is open.

type mapTabState struct {
	seg [3]widget.Clickable // the Alvo | Mapa | Ciclo switch
	tab int                 // tabAlvo, tabMapa, tabCiclo
	// code is the map picked by hand; "" follows the target.
	code    string
	change  widget.Clickable
	picking bool
	q       Input
	lastQ   string
	found   []view.MapChoice
	pick    []widget.Clickable
	sortBy  string
	sorts   [4]widget.Clickable // the fourth (Ganho) only while comparing
	rows    map[int]*widget.Clickable
	conv    [10]widget.Clickable
	list    widget.List

	// The background work (under App.mu).
	seq  int
	key  string
	view *view.MapView
	for_ string // the key view was computed for
	// The same for the equipment window's comparison build.
	cseq  int
	ckey  string
	cview *view.MapView
	cfor  string
}

const (
	tabAlvo = iota
	tabMapa
	tabCiclo
)

// mapCode is the map the tab shows: the one picked, else the target's.
func (a *App) mapCode() string {
	if a.mapTab.code != "" {
		return a.mapTab.code
	}
	return a.V.MapOfTarget(a.Build().Target)
}

// refreshMap starts the map's computation when the tab is open and the
// build or the map changed (called by each frame).
func (a *App) refreshMap() {
	s := &a.mapTab
	if s.tab != tabMapa {
		return
	}
	code := a.mapCode()
	if code == "" {
		return
	}
	a.mapJob(a.Build(), code, &s.key, &s.seq, &s.view, &s.for_)
	if a.compareOn() {
		a.mapJob(a.compareBuild(), code, &s.ckey, &s.cseq, &s.cview, &s.cfor)
	}
}

// mapJob computes build b's map list in the background when it is not the
// one last asked for (the build's own, or the comparison's).
func (a *App) mapJob(b calc.Build, code string, key *string, seq *int, out **view.MapView, done *string) {
	k := view.EncodeBuild(b) + "|" + code + "|" + a.Lang
	a.mu.Lock()
	if k == *key {
		a.mu.Unlock()
		return
	}
	*key = k
	*seq++
	n, lang := *seq, a.Lang
	a.mu.Unlock()
	go func() {
		mv := a.V.MapDamage(b, code, lang)
		a.mu.Lock()
		if n == *seq {
			*out, *done = mv, k
		}
		a.mu.Unlock()
		if a.Invalidate != nil {
			a.Invalidate()
		}
	}()
}

// mapCompare is the map list for the equipment comparison's build (nil
// when nothing is in comparison), and whether it is up to date.
func (a *App) mapCompare() (*view.MapView, bool) {
	if !a.compareOn() {
		return nil, true
	}
	s := &a.mapTab
	a.mu.Lock()
	defer a.mu.Unlock()
	return s.cview, s.cview != nil && s.cfor == s.ckey
}

// mapView is the map list last computed, and whether it is for the build
// as it is now.
func (a *App) mapView() (*view.MapView, bool) {
	s := &a.mapTab
	a.mu.Lock()
	defer a.mu.Unlock()
	return s.view, s.view != nil && s.for_ == s.key
}

// resumoTabs is the Resumo's Alvo | Mapa | Ciclo switch: three parts
// across the whole panel, the one in use filled, each with what it shows
// (the target, the map, the cycle's steps) under its name.
func (a *App) resumoTabs(gtx C) D {
	th, s := a.Th, &a.mapTab
	for i := range s.seg {
		if s.seg[i].Clicked(gtx) && i != s.tab {
			s.tab = i
			a.Desk.changed = true
		}
	}
	target := a.T("Nenhum alvo")
	if m := a.View().D.Target; m != nil {
		target = m.NameIn(a.Lang)
	}
	mapName := a.T("Nenhum mapa")
	if code := a.mapCode(); code != "" {
		mapName = a.V.MapName(code, a.Lang)
	}
	cycle := a.T("nenhum passo")
	switch n := len(a.Build().Cycle); n {
	case 0:
	case 1:
		cycle = a.T("1 passo")
	default:
		cycle = fmt.Sprintf(a.T("%d passos"), n)
	}
	labels := [3][2]string{{a.T("Alvo"), target}, {a.T("Mapa"), mapName}, {a.T("Ciclo"), cycle}}
	half := func(i int) layout.FlexChild {
		return layout.Flexed(1, func(gtx C) D {
			cl := &s.seg[i]
			return cl.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				on := i == s.tab
				title, sub := ColTitleText, ColMuted
				if on {
					title, sub = ColOnFill, ColOnFill
				}
				m := op.Record(gtx.Ops)
				dd := Inset(5, 8, 5, 8).Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return Col(1,
						func(gtx C) D { return layout.N.Layout(gtx, B(th, labels[i][0]).Sz(14).C(title).W()) },
						func(gtx C) D { return layout.N.Layout(gtx, T(th, labels[i][1]).Sz(SmallText).C(sub).Lines(1).W()) },
					)(gtx)
				})
				call := m.Stop()
				r := image.Rectangle{Max: dd.Size}
				nw, sw, ne, se := 0, 0, 0, 0
				switch i {
				case 0:
					nw, sw = 4, 4
				case len(labels) - 1:
					ne, se = 4, 4
				}
				switch {
				case on:
					FillRound(gtx, r, ColSkillPart, nw, ne, se, sw)
				case cl.Hovered():
					FillRound(gtx, r, ColSelect, nw, ne, se, sw)
				default:
					VGradient(gtx, r, ColBtnA, ColBtnB, nw, ne, se, sw)
				}
				call.Add(gtx.Ops)
				pointerCursor(gtx, dd.Size)
				return dd
			})
		})
	}
	d := layout.Flex{}.Layout(gtx, half(0), half(1), half(2))
	for i := 1; i < len(labels); i++ {
		x := d.Size.X * i / len(labels)
		Fill(gtx, image.Rect(x, 0, x+1, d.Size.Y), ColBorder)
	}
	Border(gtx, image.Rectangle{Max: d.Size}, ColBorder, 1, 4)
	return d
}

// mapConverters is the element row of the Mapa tab: each element's % as an
// average over the map.
func (a *App) mapConverters() layout.Widget {
	mv, _ := a.mapView()
	if mv == nil {
		return nil
	}
	return a.convertersOf(mv.Converters, a.T("Elemento do ataque (média no mapa):"), &a.mapTab.conv)
}

// mapPanel is the Mapa tab's body.
func (a *App) mapPanel(gtx C) D {
	th, s := a.Th, &a.mapTab
	b := a.Build()
	if s.change.Clicked(gtx) {
		s.picking = !s.picking
		if s.picking {
			gtx.Execute(keyFocus(&s.q.Ed))
		}
	}
	code := a.mapCode()
	if code == "" || s.picking {
		return a.mapPicker(gtx, b, code)
	}
	mv, fresh := a.mapView()
	if mv == nil || mv.Code != code {
		return T(th, a.T("Calculando…")).C(ColMuted).W()(gtx)
	}
	sortKeys := []string{view.MapSortUses, view.MapSortDamage, view.MapSortCount, view.MapSortGain}
	for i := range s.sorts {
		if s.sorts[i].Clicked(gtx) {
			s.sortBy = sortKeys[i]
		}
	}
	// The comparison: the same map for the compared build, its rows by
	// monster (none while it computes or for another map).
	cv, cfresh := a.mapCompare()
	if cv != nil && cv.Code != mv.Code {
		cv = nil
	}
	comparing := a.compareOn()
	cmpRow := map[int]*view.MapRow{}
	if cv != nil {
		for i := range cv.Rows {
			cmpRow[cv.Rows[i].ID] = &cv.Rows[i]
		}
	}
	rows := append([]view.MapRow(nil), mv.Rows...)
	if s.sortBy == view.MapSortGain && cv != nil {
		view.SortMapRowsByGain(rows, cv)
	} else if s.sortBy == view.MapSortGain {
		view.SortMapRows(rows, view.MapSortUses)
	} else {
		view.SortMapRows(rows, s.sortBy)
	}
	if s.rows == nil {
		s.rows = map[int]*widget.Clickable{}
	}
	for _, r := range rows {
		cl := s.rows[r.ID]
		if cl == nil {
			cl = new(widget.Clickable)
			s.rows[r.ID] = cl
		}
		if cl.Clicked(gtx) {
			id := r.ID
			s.code = mv.Code // stay on this map with the new target
			s.tab = tabAlvo
			a.Edit(func(b *calc.Build) { b.Target = id })
		}
	}

	follows := a.mapTab.code == "" || a.V.MapOfTarget(b.Target) == code
	info := mv.Code + " · " + fmt.Sprintf(a.T("%d tipos, %d monstros"), mv.Kinds, mv.Total)
	if follows {
		info = mv.Code + " · " + a.T("mapa do alvo") + " · " + fmt.Sprintf(a.T("%d tipos, %d monstros"), mv.Kinds, mv.Total)
	}
	head := func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, Col(1, B(th, mv.Name).Wrapping().W(), T(th, info).Sz(SmallText).C(ColMuted).Wrapping().W())),
			layout.Rigid(Gap(6, 0)),
			layout.Rigid(func(gtx C) D { return Button{Label: a.T("Trocar")}.Layout(gtx, th, &s.change) }),
		)
	}
	summary := func(gtx C) D {
		line := func(label, value string) layout.Widget {
			return func(gtx C) D {
				return layout.Flex{}.Layout(gtx,
					layout.Flexed(1, T(th, label).C(ColLabel).W()),
					layout.Rigid(B(th, value).W()),
				)
			}
		}
		pct := func(v *view.MapView) int {
			return int(math.Round(float64(v.OneUse) * 100 / float64(max(v.Total, 1))))
		}
		avgOf := func(v *view.MapView) string {
			if v.AvgUses > 0 {
				return a.decimal(v.AvgUses)
			}
			return "—"
		}
		one := line(a.mapT(mv.Cycle, "Mata em 1 uso"), fmt.Sprintf(a.T("%d de %d (%d%%)"), mv.OneUse, mv.Total, pct(mv)))
		avg := line(a.mapT(mv.Cycle, "Usos p/ matar, média do mapa"), avgOf(mv))
		ws := []layout.Widget{}
		if cv != nil {
			// "now -> compared", green when better, as the Alvo tab does.
			arrow := func(label, now string, then string, c color.NRGBA) layout.Widget {
				return func(gtx C) D {
					return layout.Flex{}.Layout(gtx,
						layout.Flexed(1, T(th, label).C(ColLabel).W()),
						layout.Rigid(Row(4, B(th, now).W(), T(th, "→").C(ColMuted).W(), B(th, then).C(c).W())),
					)
				}
			}
			ws = append(ws, T(th, a.compareSummary()).Sz(SmallText).C(ColCompare).W())
			one = arrow(a.mapT(mv.Cycle, "Mata em 1 uso"), fmt.Sprintf("%d (%d%%)", mv.OneUse, pct(mv)), fmt.Sprintf("%d (%d%%)", cv.OneUse, pct(cv)),
				betterColor(float64(mv.OneUse), float64(cv.OneUse), false))
			avg = arrow(a.mapT(mv.Cycle, "Usos p/ matar, média do mapa"), avgOf(mv), avgOf(cv),
				betterColor(math.Round(mv.AvgUses*10), math.Round(cv.AvgUses*10), true))
		} else if comparing {
			ws = append(ws, T(th, a.compareSummary()+" · "+a.T("Calculando…")).Sz(SmallText).C(ColCompare).W())
		}
		ws = append(ws, one, avg)
		return Box{Bg: ColHover, Line: ColSelect, Radius: 3, Pad: Inset(5, 8, 5, 8)}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return Col(2, ws...)(gtx)
		})
	}
	sorts := func(gtx C) D {
		ws := []layout.Widget{T(th, a.T("Ordenar:")).C(ColLabel).W()}
		labels := []string{"Usos p/ matar", "Dano", "Quantidade"}
		if comparing {
			labels = append(labels, "Ganho")
		}
		for i, l := range labels {
			i, l := i, l
			by := sortKeys[i]
			on := s.sortBy == by || (s.sortBy == "" || s.sortBy == view.MapSortGain && !comparing) && i == 0
			ws = append(ws, func(gtx C) D { return Button{Label: a.T(l), Down: on}.Layout(gtx, th, &s.sorts[i]) })
		}
		return Row(6, ws...)(gtx)
	}
	list := func(gtx C) D {
		return Box{Bg: ColPanel, Line: ColListBorder, Radius: 3}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			var ws []layout.Widget
			for i, r := range rows {
				r := r
				if i > 0 {
					ws = append(ws, func(gtx C) D {
						Fill(gtx, image.Rect(0, 0, gtx.Constraints.Max.X, 1), ColBodyAlt)
						return D{Size: image.Pt(gtx.Constraints.Max.X, 1)}
					})
				}
				c := cmpRow[r.ID]
				ws = append(ws, func(gtx C) D { return a.mapRow(gtx, r, c, s.rows[r.ID], mv.Cycle) })
			}
			return Col(0, ws...)(gtx)
		})
	}
	ws := []layout.Widget{head, summary, sorts, list}
	if !fresh || !cfresh && cv != nil {
		ws = append(ws, T(th, a.T("Calculando…")).Sz(SmallText).C(ColMuted).W())
	}
	ws = append(ws, T(th, a.T("Dano esperado por uso com a habilidade principal, com os buffs e o elemento do build. Clique num monstro para ele virar o alvo. Monstros e quantidades: Navegação do cliente LATAM.")).Sz(SmallText).C(ColMuted).Wrapping().W())
	return Col(6, ws...)(gtx)
}

// mapRow is one monster of the map list; with the equipment comparison
// (c, the same monster for the compared build) the damage shows the gain
// and the uses to kill "now -> compared" when they change.
func (a *App) mapRow(gtx C, r view.MapRow, c *view.MapRow, cl *widget.Clickable, cycle bool) D {
	th := a.Th
	return cl.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		m := op.Record(gtx.Ops)
		dd := Inset(4, 6, 4, 6).Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			icon := func(gtx C) D { return a.Icons.Monster(gtx, r.ID, 44) }
			// Three lines beside the sprite, each saying what it is: the
			// name and the damage per use; how many spawn and what the
			// monster is; how many uses kill it and the damage per second.
			// The tags keep their room; a long name is cut instead.
			var tags []layout.Widget
			if r.IsTarget {
				tags = append(tags, a.mapTag(a.T("ALVO"), ColSelect, ColTitleText))
			}
			if r.Boss {
				tags = append(tags, a.mapTag(a.T("CHEFE"), ColBodyAlt, ColDown))
			}
			count := T(th, fmt.Sprintf(a.T("%d no mapa"), r.Count)).Sz(SmallText).C(ColLabel).W()
			var damage layout.Widget = Gap(0, 0)
			var lines []layout.Widget
			if r.NoData {
				lines = []layout.Widget{
					Row(4, count, T(th, "·").Sz(SmallText).C(ColMuted).W()),
					T(th, a.T("sem atributos: clique para buscar no Divine Pride")).Sz(SmallText).C(ColMuted).Lines(1).W(),
				}
			} else {
				unit := T(th, a.mapT(cycle, "por uso")).Sz(SmallText).C(ColMuted).W()
				if c != nil {
					// The colour says up or down: no arrow, the name keeps its room.
					g := strings.TrimPrefix(strings.TrimPrefix(gainText(math.Round(r.Expected), math.Round(c.Expected), a.Lang), "▲ "), "▼ ")
					unit = B(th, g).Sz(SmallText).C(betterColor(math.Round(r.Expected), math.Round(c.Expected), false)).W()
				}
				damage = Row(3, B(th, view.FmtInt(int64(math.Round(r.Expected)))).C(ColTitleText).W(), unit)
				fill, ink := elementTint(r.Element)
				dot := T(th, "·").Sz(SmallText).C(ColMuted).W()
				info := Row(4,
					count, dot,
					T(th, fmt.Sprintf("%s %d · %s · %s", a.T("Nv"), r.Level, r.Race, r.Size)).Sz(SmallText).C(ColLabel).Lines(1).W(),
					a.mapTag(r.EleLabel, fill, ink),
				)
				uses := a.T("sem dano")
				usesCol := ColMuted
				switch {
				case r.Uses == 1:
					uses, usesCol = a.mapT(cycle, "mata em 1 uso"), ColUp
				case r.Uses > 1:
					uses, usesCol = fmt.Sprintf(a.mapT(cycle, "mata em %d usos"), r.Uses), ColText
				}
				if c != nil && c.Uses != r.Uses && r.Uses > 0 && c.Uses > 0 {
					uses = fmt.Sprintf(a.mapT(cycle, "mata em %d → %d usos"), r.Uses, c.Uses)
					if c.Uses == 1 {
						uses = fmt.Sprintf(a.mapT(cycle, "mata em %d → 1 uso"), r.Uses)
					}
					usesCol = betterColor(float64(r.Uses), float64(c.Uses), true)
				}
				kill := Row(4,
					B(th, uses).Sz(SmallText).C(usesCol).W(), dot,
					T(th, fmt.Sprintf(a.T("%s por segundo"), a.compact(r.DPS))).Sz(SmallText).C(ColMuted).W(),
				)
				lines = []layout.Widget{info, kill}
			}
			first := func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, B(th, r.Name).Lines(1).W()),
							layout.Rigid(Row(4, append([]layout.Widget{Gap(0, 0)}, tags...)...)),
						)
					}),
					layout.Rigid(Gap(6, 0)),
					layout.Rigid(damage),
				)
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(icon),
				layout.Rigid(Gap(8, 0)),
				layout.Flexed(1, Col(2, append([]layout.Widget{first}, lines...)...)),
			)
		})
		call := m.Stop()
		switch {
		case cl.Hovered():
			Fill(gtx, image.Rectangle{Max: dd.Size}, ColHover)
		case r.IsTarget:
			Fill(gtx, image.Rectangle{Max: dd.Size}, ColHover)
		}
		call.Add(gtx.Ops)
		pointerCursor(gtx, dd.Size)
		return dd
	})
}

// mapTag is a small colored label (ALVO, CHEFE, the element).
func (a *App) mapTag(text string, bg, ink color.NRGBA) layout.Widget {
	return func(gtx C) D {
		return Box{Bg: bg, Radius: 2, Pad: Inset(0, 4, 0, 4)}.Layout(gtx, B(a.Th, text).Sz(TinyText).C(ink).W())
	}
}

// mapPicker searches a map: the target's maps first, then what the search
// finds by name, code or monster.
func (a *App) mapPicker(gtx C, b calc.Build, code string) D {
	th, s := a.Th, &a.mapTab
	var choices []view.MapChoice
	targetMaps := a.V.TargetMaps(b.Target, a.Lang)
	search := func(gtx C) D {
		s.q.Hint = a.T("Buscar mapa (nome, código ou monstro)…")
		dd, changed, _ := s.q.Layout(gtx, th, 0)
		if changed && s.q.Text() != s.lastQ {
			s.lastQ = s.q.Text()
			s.found = nil
			if s.lastQ != "" {
				s.found = a.V.SearchMaps(s.lastQ, b.Target, a.Lang)
			}
		}
		return dd
	}
	choices = append(choices, targetMaps...)
	choices = append(choices, s.found...)
	if len(s.pick) < len(choices) {
		s.pick = append(s.pick, make([]widget.Clickable, len(choices)-len(s.pick))...)
	}
	for i, ch := range choices {
		if s.pick[i].Clicked(gtx) {
			s.code, s.picking = ch.Code, false
			if ch.Code == a.V.MapOfTarget(b.Target) {
				s.code = "" // back to following the target
			}
			s.q.Ed.SetText("")
			s.lastQ, s.found = "", nil
			a.Desk.changed = true
		}
	}
	header := func(t string) layout.Widget {
		return func(gtx C) D {
			return Box{Bg: ColBodyAlt, Pad: Inset(2, 6, 2, 6)}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return B(th, t).Sz(SmallText).C(ColLabel).W()(gtx)
			})
		}
	}
	item := func(i int, ch view.MapChoice) layout.Widget {
		return func(gtx C) D {
			cl := &s.pick[i]
			return cl.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				m := op.Record(gtx.Ops)
				dd := Inset(4, 6, 4, 6).Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					sub := ch.Code
					if ch.LvMax > 0 {
						sub += fmt.Sprintf(" · %s %d–%d", a.T("Nv"), ch.LvMin, ch.LvMax)
					}
					if ch.Target > 0 {
						sub += fmt.Sprintf(" · %s ×%d", a.T("alvo"), ch.Target)
					}
					if ch.Via != "" {
						sub += " · " + fmt.Sprintf(a.T("entrada: %s"), ch.Via)
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, Col(1, B(th, ch.Name).Lines(1).W(), T(th, sub).Sz(SmallText).C(ColMuted).Lines(1).W())),
						layout.Rigid(T(th, fmt.Sprintf(a.T("%d tipos · %d"), ch.Kinds, ch.Total)).Sz(SmallText).C(ColLabel).W()),
					)
				})
				call := m.Stop()
				if cl.Hovered() || ch.Code == code {
					Fill(gtx, image.Rectangle{Max: dd.Size}, ColHover)
				}
				call.Add(gtx.Ops)
				pointerCursor(gtx, dd.Size)
				return dd
			})
		}
	}
	var list []layout.Widget
	if len(targetMaps) > 0 {
		list = append(list, header(a.T("Onde o alvo aparece")))
		for i, ch := range targetMaps {
			list = append(list, item(i, ch))
		}
	}
	if s.lastQ != "" {
		list = append(list, header(fmt.Sprintf(a.T("Resultados para “%s”"), s.lastQ)))
		if len(s.found) == 0 {
			list = append(list, func(gtx C) D {
				return Inset(4, 6, 4, 6).Layout(gtx, T(th, a.T("Nenhum mapa encontrado.")).C(ColMuted).W())
			})
		}
		for i, ch := range s.found {
			list = append(list, item(len(targetMaps)+i, ch))
		}
	}
	ws := []layout.Widget{}
	if code == "" {
		ws = append(ws, T(th, a.T("O alvo não aparece em nenhum mapa da Navegação do cliente. Busque um mapa:")).C(ColLabel).Wrapping().W())
	} else {
		ws = append(ws, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, T(th, a.T("Trocar o mapa")).C(ColLabel).W()),
				layout.Rigid(func(gtx C) D { return Button{Label: a.T("Voltar")}.Layout(gtx, th, &s.change) }),
			)
		})
	}
	ws = append(ws, search)
	if len(list) > 0 {
		ws = append(ws, func(gtx C) D {
			return Box{Bg: ColTipBG, Line: ColListBorder, Radius: 3}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return Col(0, list...)(gtx)
			})
		})
	}
	ws = append(ws, T(th, a.T("A busca acha o mapa pelo nome, pelo código (jor_ab02), por um monstro dele ou pela entrada (ba_in01 dá as Ecosferas).")).Sz(SmallText).C(ColMuted).Wrapping().W())
	return Col(6, ws...)(gtx)
}

// compact is a big number in a few characters: 11,7M, 980k.
func (a *App) compact(x float64) string {
	switch {
	case x >= 1e9:
		return a.decimal(math.Round(x/1e7)/100) + "B"
	case x >= 1e6:
		return a.decimal(math.Round(x/1e4)/100) + "M"
	case x >= 1e4:
		return strconv.Itoa(int(math.Round(x/1e3))) + "k"
	}
	return view.FmtInt(int64(math.Round(x)))
}

// lapWords are the Mapa tab's texts in laps, for a build with a cycle: its
// damage, uses to kill and DPS are a lap of the cycle's.
var lapWords = map[string]string{
	"Mata em 1 uso":                "Mata em 1 volta",
	"Usos p/ matar, média do mapa": "Voltas p/ matar, média do mapa",
	"por uso":                      "por volta",
	"mata em 1 uso":                "mata em 1 volta",
	"mata em %d usos":              "mata em %d voltas",
	"mata em %d → %d usos":         "mata em %d → %d voltas",
	"mata em %d → 1 uso":           "mata em %d → 1 volta",
}

// mapT translates a Mapa tab text, in laps when cycle is true.
func (a *App) mapT(cycle bool, s string) string {
	if l, ok := lapWords[s]; ok && cycle {
		return a.T(l)
	}
	return a.T(s)
}
