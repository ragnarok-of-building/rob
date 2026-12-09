package ui

import (
	"context"
	"fmt"
	"strings"

	"gioui.org/layout"
	"gioui.org/widget"

	"ragnarok-of-building/internal/view"
)

// ---- Comparar talentos (win-traits) ----
//
// The build's traits next to the best pairs of traits and the best
// distribution found, each with its own trait enchants picked again.

type traitsState struct {
	open      widget.Clickable // the status window's and the optimizer's button
	openOpt   widget.Clickable
	run       widget.Clickable
	goal      Select
	goalVal   string
	any       Checkbox
	anyLevel  bool
	apply     [8]widget.Clickable
	optApply  widget.Clickable
	applyBest widget.Clickable // the summary's
	pointLocks

	res  *view.TraitView
	key  string // build of res, to say when it is stale
	busy bool
	seq  int
	stop context.CancelFunc // the search running
}

func (a *App) showTraits() {
	if !a.wTraits.Open {
		a.Desk.Toggle(a.wTraits)
	}
	a.Desk.Raise(a.wTraits)
	a.runTraits()
}

// runTraits compares in the background.
func (a *App) runTraits() {
	s := &a.traits
	if s.goalVal == "" {
		s.goalVal = view.GoalDamage
	}
	a.mu.Lock()
	s.seq++
	seq, b, lang := s.seq, a.b.Clone(), a.Lang
	o := view.TraitOptions{Goal: s.goalVal, AnyLevel: s.anyLevel, Locked: s.locked, Min: s.min}
	s.busy = true
	if s.stop != nil {
		s.stop() // a new search replaces the one running
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.stop = cancel
	a.mu.Unlock()
	key := view.EncodeBuild(b)
	go func() {
		defer cancel()
		res := a.V.CompareTraits(ctx, b, o, lang)
		a.mu.Lock()
		if seq == s.seq {
			s.res, s.busy, s.key = &res, false, key
		}
		a.mu.Unlock()
		if a.Invalidate != nil {
			a.Invalidate()
		}
	}()
}

// traitsText is "POW 100 · CRT 97".
func (a *App) traitsText(tr [6]int) string {
	var out []string
	for i, v := range tr {
		if v > 0 {
			out = append(out, fmt.Sprintf("%s %d", a.T(traitNames[i]), v))
		}
	}
	if len(out) == 0 {
		return "—"
	}
	return strings.Join(out, " · ")
}

// changeWidgets are the values that change from now to to, each as
// "POW 0 → 100" with the new value bold.
func (a *App) changeWidgets(names [6]string, now, to [6]int) []layout.Widget {
	th := a.Th
	var ws []layout.Widget
	for i := range to {
		if to[i] != now[i] {
			ws = append(ws, Row(4, T(th, a.T(names[i])).C(ColLabel).W(), T(th, fmt.Sprintf("%d →", now[i])).W(), B(th, fmt.Sprint(to[i])).W()))
		}
	}
	return ws
}

func (a *App) traitsBody(gtx C) D {
	th, s := a.Th, &a.traits
	if s.run.Clicked(gtx) {
		a.runTraits()
	}
	a.mu.Lock()
	res, busy, key := s.res, s.busy, s.key
	a.mu.Unlock()
	goals := a.goalOptions()
	note := func(t string) layout.Widget { return T(th, t).Sz(SmallText).C(ColMuted).Wrapping().W() }
	kids := []layout.Widget{
		note(a.T("Compara distribuições de talentos contra o alvo. Cada coluna já vem com os melhores encantamentos que dependem de talento (Constelação, Varmunt...) nas peças que você usa.")),
		Row(8,
			T(th, a.T("Objetivo")).W(),
			func(gtx C) D {
				d, v, ok := s.goal.Layout(gtx, th, a.Desk, goals, s.goalVal, 130)
				if ok {
					s.goalVal = v
					a.runTraits()
				}
				return d
			},
			func(gtx C) D {
				d, toggled := s.any.Layout(gtx, th, s.anyLevel, a.T("Qualquer nível de encantamento"))
				if toggled {
					s.anyLevel = !s.anyLevel
					a.runTraits()
				}
				return d
			},
			func(gtx C) D {
				label := a.T("Calcular")
				if busy {
					label = a.T("Calculando…")
				}
				return Button{Label: label, Disabled: busy, MinWidth: 80}.Layout(gtx, th, &s.run)
			},
		),
	}
	if res == nil || !res.NotFourth {
		kids = append(kids, a.locksPanel(&s.pointLocks, traitNames, a.Build().Traits, 0,
			"Travado: o talento fica no número ao lado. Destravado, o número é o mínimo: a busca não desce dele.",
			a.runTraits))
	}
	switch {
	case res == nil:
	case res.NotFourth:
		kids = append(kids, note(a.T("Só as classes de 4ª têm talentos.")))
	case res.TooHigh:
		kids = append(kids, note(a.T("Os mínimos e cadeados gastam mais pontos do que o nível dá.")))
	case res.NoTarget:
		kids = append(kids, note(a.T("Escolha um alvo na janela de dano (Alt+D) primeiro.")))
	case res.NoDamage:
		kids = append(kids, note(a.T("O ataque não causa dano neste alvo: confira a arma, a habilidade e o elemento.")))
	default:
		n := len(res.Cols)
		// A column belongs to the build it was made for: on other gear its
		// enchants would go to the wrong item.
		stale := key != view.EncodeBuild(a.Build())
		best := -1 // the last column is the best found, marked when it gains
		if n > 1 && res.Cols[n-1].Gain.Better {
			best = n - 1
		}
		for i := range min(n, len(s.apply)) {
			if i > 0 && s.apply[i].Clicked(gtx) && !stale && !busy {
				tr, enc := res.Cols[i].Traits, res.Cols[i].Enchants
				a.SetBuild(a.V.ApplyTraits(a.Build(), tr, enc))
				a.Say(a.T("Talentos e encantamentos aplicados."), false)
			}
		}
		if s.applyBest.Clicked(gtx) && best > 0 && !stale && !busy {
			a.SetBuild(a.V.ApplyTraits(a.Build(), res.Cols[best].Traits, res.Cols[best].Enchants))
			a.Say(a.T("Talentos e encantamentos aplicados."), false)
		}
		head := fmt.Sprintf("%s: %s · %s: %d · %s", a.T("Alvo"), res.Target, a.T("pontos"), res.Budget, fmt.Sprintf(a.T("%d distribuições testadas"), res.Tested))
		if res.Used > res.Budget {
			head += " · " + fmt.Sprintf(a.T("seu build usa %d, mais do que o nível dá"), res.Used)
		}
		if res.Partial {
			head += " · " + a.T("parou no limite de tempo")
		}
		if !busy && stale {
			head += " · " + a.T("o build mudou: calcule de novo")
		}
		kids = append(kids, T(th, head).Sz(SmallText).C(ColLabel).Wrapping().W())
		if best > 0 {
			c := res.Cols[best]
			kids = append(kids, a.bestSummary(res.Tested, c.Gain.Diff, res.Rows, best,
				a.changeWidgets(traitNames, res.Cols[0].Traits, c.Traits), &s.applyBest, stale || busy))
		}
		kids = append(kids,
			func(gtx C) D {
				return compareGrid(gtx, n, layout.Start, nil, func(gtx C, i int) D { return a.traitCol(gtx, res.Cols[i], i, best, stale || busy) })
			},
			func(gtx C) D {
				return a.compareTableBest(gtx, &view.CompareView{Cols: make([]view.CompareCol, n), Rows: res.Rows}, best)
			},
		)
	}
	return Col(6, kids...)(gtx)
}

// traitCol is one distribution (best: the column marked as the best found,
// -1 none).
func (a *App) traitCol(gtx C, c view.TraitCol, i, best int, off bool) D {
	th := a.Th
	rows := []layout.Widget{T(th, a.traitsText(c.Traits)).Wrapping().W()}
	for _, e := range c.Enchants {
		t := T(th, e.Name+" ("+e.SlotLabel+")").Sz(SmallText).C(ColMuted)
		if e.Changed {
			t = t.C(ColLink)
		}
		rows = append(rows, t.Wrapping().W())
	}
	if i > 0 {
		rows = append(rows, func(gtx C) D {
			b := Button{Label: a.T("Aplicar")}
			if i == best {
				b = fillButton(a.T("Aplicar"), ColFillUp)
			}
			b.Disabled = off
			return b.Layout(gtx, th, &a.traits.apply[min(i, len(a.traits.apply)-1)])
		})
	}
	return a.bestCard(gtx, c.Title, i == best, i == 0, rows)
}

// optTraits is the optimizer's suggestion about traits, on a green card
// over the results: what each trait goes to and the gain, marked MAIOR
// GANHO when no swap in the list gains more (top: the list's best, in %).
func (a *App) optTraits(c *view.TraitCol, top float64) layout.Widget {
	th, s := a.Th, &a.traits
	return func(gtx C) D {
		// On other gear its enchants would go to the wrong item; applied,
		// there is nothing left to do.
		now := a.Build()
		off := now.Job != c.Build.Job || now.BaseLv != c.Build.BaseLv || now.Traits == c.Traits
		for _, e := range c.Enchants {
			off = off || now.Equip[e.Slot].Item != c.Build.Equip[e.Slot].Item
		}
		if s.optApply.Clicked(gtx) && !off {
			a.SetBuild(a.V.ApplyTraits(a.Build(), c.Traits, c.Enchants))
			a.Say(a.T("Talentos e encantamentos aplicados."), false)
		}
		if s.openOpt.Clicked(gtx) {
			a.showTraits()
		}
		head := []layout.FlexChild{}
		if view.GainPct(c.Gain.Diff) >= top {
			head = append(head, layout.Rigid(badge(th, a.T("MAIOR GANHO"), ColFillUp)), layout.Rigid(Gap(8, 0)))
		}
		head = append(head,
			layout.Flexed(1, B(th, a.T("Mudando os talentos")).Sz(14).W()),
			layout.Rigid(B(th, c.Gain.Diff).Sz(20).C(ColUp).W()),
		)
		changes := a.changeWidgets(traitNames, now.Traits, c.Traits)
		var ench []string
		for _, e := range c.Enchants {
			if e.Changed {
				ench = append(ench, e.Name+" ("+e.SlotLabel+")")
			}
		}
		apply := fillButton(a.T("Aplicar talentos"), ColFillUp)
		apply.Disabled = off
		rows := []layout.Widget{
			func(gtx C) D { return layout.Flex{Alignment: layout.Middle}.Layout(gtx, head...) },
			Row(14, changes...),
		}
		if len(ench) > 0 {
			rows = append(rows, T(th, a.T("Encantamentos")+": "+strings.Join(ench, " · ")).Sz(SmallText).Wrapping().W())
		}
		rows = append(rows, Row(6,
			func(gtx C) D { return apply.Layout(gtx, th, &s.optApply) },
			func(gtx C) D { return Button{Label: a.T("Comparar talentos")}.Layout(gtx, th, &s.openOpt) },
		))
		return Box{Bg: ColUpBg, Line: ColUp, Radius: 4, Pad: Inset(8, 10, 8, 10)}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return Col(6, rows...)(gtx)
		})
	}
}

// pickTraits applies a Melhor carta row that also changes the traits.
func (a *App) pickTraits(id int, tr [6]int) {
	s := &a.slot
	if s.card < 0 {
		return
	}
	b := a.V.Swap(a.Build(), s.key, id, s.card)
	b.Traits = tr
	a.SetBuild(b)
	a.Say(a.T("Talentos e encantamentos aplicados."), false)
	s.card, s.bestOn = -1, false
	s.q.Ed.SetText("")
	s.lastQ = ""
	a.search(0)
}
