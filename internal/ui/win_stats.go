package ui

import (
	"context"
	"fmt"
	"strings"

	"gioui.org/layout"
	"gioui.org/widget"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/view"
)

// ---- Otimizar atributos (win-stats) ----
//
// The build's stats next to the best distributions of the status points
// by a goal: only the points left, or all of them again with locks and
// minimums, keeping the variable cast, ASPD and immunities when asked.

type statsState struct {
	open    widget.Clickable // the status window's button
	run     widget.Clickable
	goal    Select
	goalVal string
	mode    [2]widget.Clickable // only the points left, all of them
	all     bool
	keep    [3]Checkbox
	// The kept ones are on unless turned off.
	noCast, noASPD, noImmune bool
	apply                    [8]widget.Clickable
	applyBest                widget.Clickable // the summary's
	pointLocks

	res  *view.StatView
	key  string // build of res, to say when it is stale
	busy bool
	seq  int
	stop context.CancelFunc // the search running
}

// showStats opens the window: on the points left when there are some,
// otherwise on all of them.
func (a *App) showStats() {
	s := &a.stats
	a.mu.Lock()
	r := calc.Compute(a.b, a.V.Catalog())
	a.mu.Unlock()
	s.all = r.Points <= 0
	if !a.wStats.Open {
		a.Desk.Toggle(a.wStats)
	}
	a.Desk.Raise(a.wStats)
	a.runStats()
}

// runStats searches in the background; a new search replaces the one
// running.
func (a *App) runStats() {
	s := &a.stats
	if s.goalVal == "" {
		s.goalVal = view.GoalDamage
	}
	a.mu.Lock()
	s.seq++
	seq, b, lang := s.seq, a.b.Clone(), a.Lang
	o := view.StatOptions{Goal: s.goalVal, All: s.all, KeepCast: !s.noCast, KeepASPD: !s.noASPD, KeepImmune: !s.noImmune,
		Locked: s.locked, Min: s.min}
	s.busy = true
	if s.stop != nil {
		s.stop()
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.stop = cancel
	a.mu.Unlock()
	key := view.EncodeBuild(b)
	go func() {
		defer cancel()
		res := a.V.OptimizeStats(ctx, b, o, lang)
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

func (a *App) statsBody(gtx C) D {
	th, s := a.Th, &a.stats
	if s.run.Clicked(gtx) {
		a.runStats()
	}
	for i := range s.mode {
		if s.mode[i].Clicked(gtx) && s.all != (i == 1) {
			s.all = i == 1
			a.runStats()
		}
	}
	a.mu.Lock()
	res, busy, key := s.res, s.busy, s.key
	a.mu.Unlock()
	b := a.Build()
	note := func(t string) layout.Widget { return T(th, t).Sz(SmallText).C(ColMuted).Wrapping().W() }

	var goals []Option
	for _, g := range view.BAGoals {
		if g[0] != view.GoalFixed { // no attribute shortens the fixed cast
			goals = append(goals, Option{g[0], a.T(a.goalName(g[1]))})
		}
	}
	left := a.T("Só os pontos que sobram")
	if res != nil && res.Left > 0 {
		left = fmt.Sprintf(a.T("Só os %d que sobram"), res.Left)
	}
	kids := []layout.Widget{
		note(a.T("Distribui os pontos de atributo contra o alvo e mostra o que cada distribuição ganha e perde. Itens que pedem atributo base (FOR base ≥ 120...) já entram na conta.")),
		Row(8,
			T(th, a.T("Objetivo")).W(),
			func(gtx C) D {
				d, v, ok := s.goal.Layout(gtx, th, a.Desk, goals, s.goalVal, 150)
				if ok {
					s.goalVal = v
					a.runStats()
				}
				return d
			},
			func(gtx C) D { return Button{Label: left, Down: !s.all}.Layout(gtx, th, &s.mode[0]) },
			func(gtx C) D { return Button{Label: a.T("Redistribuir tudo"), Down: s.all}.Layout(gtx, th, &s.mode[1]) },
			func(gtx C) D {
				label := a.T("Calcular")
				if busy {
					label = a.T("Calculando…")
				}
				return Button{Label: label, Disabled: busy, MinWidth: 80}.Layout(gtx, th, &s.run)
			},
		),
	}
	if s.all {
		kids = append(kids, a.statsKeep(), a.statsLocks(b))
	}
	switch {
	case res == nil:
	case res.NoTarget:
		kids = append(kids, note(a.T("Escolha um alvo na janela de dano (Alt+D) primeiro.")))
	case res.NoDamage:
		kids = append(kids, note(a.T("O ataque não causa dano neste alvo: confira a arma, a habilidade e o elemento.")))
	case res.NoPoints:
		kids = append(kids, note(a.T("Não sobram pontos de atributo: use Redistribuir tudo.")))
	case res.TooHigh:
		kids = append(kids, note(a.T("Os mínimos e cadeados gastam mais pontos do que o nível dá.")))
	default:
		n := len(res.Cols)
		stale := key != view.EncodeBuild(b)
		best := -1 // the last column is the best found, marked when it gains
		if n > 1 && res.Cols[n-1].Gain.Better {
			best = n - 1
		}
		for i := range min(n, len(s.apply)) {
			if i > 0 && s.apply[i].Clicked(gtx) && !stale && !busy {
				a.SetBuild(a.V.ApplyStats(a.Build(), res.Cols[i].Stats))
				a.Say(a.T("Atributos aplicados."), false)
			}
		}
		if s.applyBest.Clicked(gtx) && best > 0 && !stale && !busy {
			a.SetBuild(a.V.ApplyStats(a.Build(), res.Cols[best].Stats))
			a.Say(a.T("Atributos aplicados."), false)
		}
		head := fmt.Sprintf("%s · %s: %d · %s", a.T(a.goalName(goalLabel(res.Goal))), a.T("pontos"), res.Budget, fmt.Sprintf(a.T("%d distribuições testadas"), res.Tested))
		if res.Target != "" {
			head = a.T("Alvo") + ": " + res.Target + " · " + head
		}
		if res.Partial {
			head += " · " + a.T("parou no limite de tempo")
		}
		if !busy && stale {
			head += " · " + a.T("o build mudou: calcule de novo")
		}
		kids = append(kids, T(th, head).Sz(SmallText).C(ColLabel).Wrapping().W())
		if len(res.Kept) > 0 {
			kids = append(kids, note(a.T("Mantendo")+": "+strings.Join(res.Kept, " · ")))
		}
		if n < 2 {
			kids = append(kids, note(a.T("Nenhuma distribuição mantém o que foi pedido.")))
			break
		}
		if best > 0 {
			c := res.Cols[best]
			kids = append(kids, a.bestSummary(res.Tested, c.Gain.Diff, res.Rows, best,
				a.changeWidgets(statNames, res.Cols[0].Stats, c.Stats), &s.applyBest, stale || busy))
		}
		kids = append(kids,
			func(gtx C) D {
				return compareGrid(gtx, n, layout.Start, nil, func(gtx C, i int) D { return a.statCol(gtx, res.Cols, i, best, stale || busy) })
			},
			func(gtx C) D {
				return a.compareTableBest(gtx, &view.CompareView{Cols: make([]view.CompareCol, n), Rows: res.Rows}, best)
			},
		)
		if res.Cols[n-1].Left > 1 {
			kids = append(kids, note(fmt.Sprintf(a.T("Sobram %d pontos na melhor porque nenhum atributo dá para subir com eles sem perder mais de 0,1%% (ou o que foi pedido para manter)."), res.Cols[n-1].Left)))
		}
	}
	return Col(6, kids...)(gtx)
}

// statsKeep are the "keep" checkboxes.
func (a *App) statsKeep() layout.Widget {
	th, s := a.Th, &a.stats
	box := func(i int, on *bool, label string) layout.Widget {
		return func(gtx C) D {
			d, toggled := s.keep[i].Layout(gtx, th, !*on, a.T(label))
			if toggled {
				*on = !*on
				a.runStats()
			}
			return d
		}
	}
	return Row(14,
		box(0, &s.noCast, "Não piorar a conjuração variável"),
		box(1, &s.noASPD, "Não piorar a ASPD"),
		box(2, &s.noImmune, "Manter as imunidades (tolerância 100%)"),
	)
}

// statsLocks are the locks and minimums of each stat.
func (a *App) statsLocks(b calc.Build) layout.Widget {
	return a.locksPanel(&a.stats.pointLocks, statNames, b.Stats, 1,
		"Travado: o atributo fica no número ao lado. Destravado, o número é o mínimo: a busca não desce dele (ex.: a DES que a classe precisa).",
		a.runStats)
}

// pointLocks are the locks and minimums of six points (stats, traits).
type pointLocks struct {
	lock   [6]widget.Clickable
	locked [6]bool
	mins   [6]NumInput
	min    [6]int
}

// locksPanel lays out a lock and a number for each of six points: locked,
// the point stays at the number; unlocked, the number is its minimum.
// cur are the build's values (a lock with nothing typed takes them), least
// the lowest a point can be, help the line on top; changed reruns the
// search.
func (a *App) locksPanel(l *pointLocks, names [6]string, cur [6]int, least int, help string, changed func()) layout.Widget {
	th := a.Th
	return func(gtx C) D {
		var cells []layout.Widget
		for i := range 6 {
			if l.lock[i].Clicked(gtx) {
				l.locked[i] = !l.locked[i]
				// Locked with nothing typed: at the build's value.
				if l.locked[i] && l.min[i] <= least {
					l.min[i] = cur[i]
				}
				changed()
			}
			cells = append(cells, func(gtx C) D {
				// The box is the minimum, or the value the lock holds.
				label, field := a.T("travar"), a.T("mín.")
				if l.locked[i] {
					label, field = a.T("travado"), "="
				}
				return Row(4,
					B(th, a.T(names[i])).W(),
					func(gtx C) D { return Button{Label: label, Down: l.locked[i]}.Layout(gtx, th, &l.lock[i]) },
					T(th, field).Sz(SmallText).C(ColMuted).W(),
					func(gtx C) D {
						d, v, ok := l.mins[i].Layout(gtx, th, max(least, l.min[i]), 34)
						if ok && v != l.min[i] {
							l.min[i] = max(least, v)
							changed()
						}
						return d
					},
				)(gtx)
			})
		}
		return Box{Bg: ColPanel, Line: ColListBorder, Pad: Inset(4, 6, 4, 6)}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return Col(4,
				T(th, a.T(help)).Sz(SmallText).C(ColMuted).Wrapping().W(),
				Row(14, cells[:3]...),
				Row(14, cells[3:]...),
			)(gtx)
		})
	}
}

// statCol is one distribution: each stat from the build's to the column's
// (best: the column marked as the best found, -1 none).
func (a *App) statCol(gtx C, cols []view.StatCol, i, best int, off bool) D {
	th, c := a.Th, cols[i]
	cur := cols[0].Stats
	var rows []layout.Widget
	for k, v := range c.Stats {
		val, diff, col := fmt.Sprint(v), "", ColText
		if d := v - cur[k]; d != 0 {
			val = fmt.Sprintf("%d → %d", cur[k], v)
			diff, col = fmt.Sprintf("%+d", d), ColUp
			if d < 0 {
				diff, col = strings.Replace(diff, "-", "−", 1), ColDown
			}
		}
		rows = append(rows, Row(4, Fixed(34, T(th, a.T(statNames[k])).C(ColLabel).W()), Fixed(70, T(th, val).W()), B(th, diff).C(col).W()))
	}
	leftCol := ColMuted
	if i == 0 && c.Left > 0 {
		leftCol = ColCompare
	}
	rows = append(rows, T(th, fmt.Sprintf(a.T("Sobram %d pontos"), c.Left)).Sz(SmallText).C(leftCol).W())
	if i > 0 {
		rows = append(rows, func(gtx C) D {
			b := Button{Label: a.T("Aplicar")}
			if i == best {
				b = fillButton(a.T("Aplicar"), ColFillUp)
			}
			b.Disabled = off
			return b.Layout(gtx, th, &a.stats.apply[min(i, len(a.stats.apply)-1)])
		})
	}
	return a.bestCard(gtx, c.Title, i == best, i == 0, rows)
}

// pointsStrip is the status window's way into a search: the points left
// (left is the text with %d), amber with its button filled while some are
// left, and the typing hint.
func (a *App) pointsStrip(points int, left, label string, cl *widget.Clickable, open func()) layout.Widget {
	th := a.Th
	return func(gtx C) D {
		if cl.Clicked(gtx) {
			open()
		}
		bg, line, text, col := rgb(0xf6f8fc), ColListBorder, a.T("Todos os pontos usados"), ColLabel
		btn := Button{Label: a.T(label)}
		switch {
		case points > 0:
			bg, line, text, col = ColCompareBg, ColCompare, fmt.Sprintf(a.T(left), points), ColCompare
			btn = fillButton(a.T(label), ColFillWarn)
		case points < 0:
			text, col = fmt.Sprintf(a.T("%d pontos a mais do que o nível dá"), -points), ColDown
		}
		return Box{Bg: bg, Line: line, Radius: 3, Pad: Inset(4, 8, 4, 6)}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, Col(1,
					B(th, text).C(col).W(),
					T(th, a.T("Shift+clique: ±10 · ou digite")).Sz(SmallText).C(ColMuted).W(),
				)),
				layout.Rigid(func(gtx C) D { return btn.Layout(gtx, th, cl) }),
			)
		})
	}
}
