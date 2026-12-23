package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
	"ragnarok-of-building/internal/view"
)

// The Resumo's Ciclo tab: the build's skill cycle (calc.Build.Cycle), a
// fixed sequence of attacks used over and over, with the damage of a lap,
// its length and the damage per second, a lap's time line and the steps.
// The build view computes it (view.CycleView), with the target's.

type cycleTabState struct {
	add, clear widget.Clickable
	adding     bool // the list of attacks to add is open
	q          Input
	up, down   []widget.Clickable
	del        []widget.Clickable
	parts      [][]NumInput // each step's hits of each kind
	opts       map[int]*widget.Clickable
	// added: the step just added, said in green in the list for addedFor;
	// addedAt is set at its first frame.
	added   string
	addedAt time.Time
}

// addedFor is how long the list says which step was just added.
const addedFor = 2500 * time.Millisecond

// editCycle changes the build's cycle on a copy (the view still holds the
// old one).
func (a *App) editCycle(f func(c []int) []int) {
	a.Edit(func(b *calc.Build) { b.Cycle = f(slices.Clone(b.Cycle)) })
}

// cyclePanel is the Ciclo tab's body.
func (a *App) cyclePanel(gtx C) D {
	th, s := a.Th, &a.cycle
	v := a.View()
	cv := v.Cycle
	if s.add.Clicked(gtx) {
		s.adding = !s.adding
		if s.adding {
			gtx.Execute(keyFocus(&s.q.Ed))
		}
	}
	if s.clear.Clicked(gtx) {
		a.editCycle(func([]int) []int { return nil })
	}
	if cv == nil {
		return T(th, a.T("Escolha um alvo para ver o dano.")).C(ColMuted).Wrapping().W()(gtx)
	}
	if s.adding {
		return a.cycleAdd(gtx, cv)
	}
	n := len(cv.Steps)
	for len(s.up) < n {
		s.up, s.down, s.del = append(s.up, widget.Clickable{}), append(s.down, widget.Clickable{}), append(s.del, widget.Clickable{})
	}
	for len(s.parts) < n {
		s.parts = append(s.parts, nil)
	}
	for i := 0; i < n; i++ {
		i := i
		switch {
		case s.up[i].Clicked(gtx) && i > 0:
			a.editCycle(func(c []int) []int {
				if i < len(c) {
					c[i-1], c[i] = c[i], c[i-1]
				}
				return c
			})
		case s.down[i].Clicked(gtx) && i < n-1:
			a.editCycle(func(c []int) []int {
				if i+1 < len(c) {
					c[i], c[i+1] = c[i+1], c[i]
				}
				return c
			})
		case s.del[i].Clicked(gtx):
			a.editCycle(func(c []int) []int {
				if i < len(c) {
					c = slices.Delete(c, i, i+1)
				}
				return c
			})
		}
	}
	buttons := Row(6,
		func(gtx C) D { return Button{Label: "+ " + a.T("Adicionar passo")}.Layout(gtx, th, &s.add) },
		func(gtx C) D { return Button{Label: a.T("Limpar"), Disabled: n == 0}.Layout(gtx, th, &s.clear) },
	)
	note := T(th, a.T("Dano esperado por uso de cada skill contra o alvo, com os buffs e o elemento do build. Tempo do passo: espera (recarga da própria skill) + o maior entre conjuração + pós-conjuração e a velocidade de ataque (que corre junto com a conjuração, como no LATAM Tools). A volta se repete; a duração é a de uma volta com o ciclo já rodando.")).Sz(SmallText).C(ColMuted).Wrapping().W()
	if n == 0 {
		return Col(6,
			T(th, a.T("Monte uma sequência de skills: o ciclo repete essa ordem e soma o dano e o tempo de cada volta.")).C(ColLabel).Wrapping().W(),
			buttons, note,
		)(gtx)
	}
	cmp, comparing := a.compareView()
	var ccv *view.CycleView
	if comparing {
		ccv = cmp.Cycle
	}
	ws := []layout.Widget{
		func(gtx C) D { return a.cycleSummary(gtx, v, cv, ccv) },
	}
	if cv.LapMs > 0 {
		ws = append(ws, func(gtx C) D { return a.cycleBar(gtx, cv) })
	}
	ws = append(ws, func(gtx C) D { return a.cycleSteps(gtx, cv) }, buttons)
	if i := cv.IdleStep; i >= 0 {
		st := cv.Steps[i]
		msg := fmt.Sprintf(a.T("O %dº passo espera %s pela recarga de %s: a volta não fica mais curta que essa recarga, então mais velocidade (ASPD, conjuração, pós) só aumenta esse tempo parado. Ele pode receber outros passos."), i+1, a.seconds(st.WaitMs), st.Name)
		ws = append(ws, func(gtx C) D {
			bg, line, ink := cycleWaitColors()
			return Box{Bg: bg, Line: line, Radius: 3, Pad: Inset(5, 8, 5, 8)}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return T(th, msg).Sz(SmallText).C(ink).Wrapping().W()(gtx)
			})
		})
	}
	ws = append(ws, note)
	return Col(6, ws...)(gtx)
}

// cycleSummary is the box on top: the damage of a lap, its length, the
// cycle's DPS against the main skill's alone, when the target dies and the
// SP; with the equipment comparison, "now -> compared".
func (a *App) cycleSummary(gtx C, v view.BuildView, cv, ccv *view.CycleView) D {
	th := a.Th
	num := func(x float64) string { return view.FmtInt(int64(math.Round(x))) }
	arrow := T(th, "→").C(ColMuted).W()
	label := func(t string) layout.Widget { return T(th, a.T(t)).C(ColLabel).W() }
	title := label("Dano por volta do ciclo")
	if ccv != nil {
		title = func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, label("Dano por volta do ciclo")),
				layout.Rigid(T(th, a.compareSummary()).Sz(SmallText).C(ColCompare).W()),
			)
		}
	}
	steps := 0
	for _, st := range cv.Steps {
		if !st.Missing {
			steps++
		}
	}
	lap := fmt.Sprintf(a.T("em %s · %d passos"), a.seconds(int(math.Round(cv.LapMs))), steps)
	if steps == 1 {
		lap = fmt.Sprintf(a.T("em %s · 1 passo"), a.seconds(int(math.Round(cv.LapMs))))
	}
	if !cv.Lap.Steady() {
		lap = "~" + lap
	}
	big := []layout.Widget{B(th, num(cv.Damage)).Sz(22).C(ColTitleText).W()}
	lapRow := []layout.Widget{T(th, lap).C(ColLabel).W()}
	dps := []layout.Widget{label("DPS do ciclo"), B(th, num(cv.DPS)).W()}
	if ccv != nil {
		// Two big numbers fill the column: the gain goes on the line below.
		c := betterColor(math.Round(cv.Damage), math.Round(ccv.Damage), false)
		big = append(big, T(th, "→").Sz(16).C(ColMuted).W(), B(th, num(ccv.Damage)).Sz(22).C(c).W())
		lapRow = append(lapRow, B(th, gainText(math.Round(cv.Damage), math.Round(ccv.Damage), a.Lang)).C(c).W())
		if math.Round(ccv.DPS) != math.Round(cv.DPS) {
			dc := betterColor(math.Round(cv.DPS), math.Round(ccv.DPS), false)
			dps = append(dps, arrow, B(th, num(ccv.DPS)).C(dc).W(), T(th, gainText(math.Round(cv.DPS), math.Round(ccv.DPS), a.Lang)).C(dc).W())
		}
	}
	ws := []layout.Widget{title, Row(8, big...), Row(6, lapRow...)}
	if l := cv.Lap; !l.Steady() {
		msg := fmt.Sprintf(a.T("Estimativa: as voltas não se repetem iguais (de %s a %s); a duração é a média."), a.seconds(l.MinMs), a.seconds(l.MaxMs))
		if l.Period > 1 {
			msg = fmt.Sprintf(a.T("Estimativa: as voltas alternam de %s a %s e se repetem a cada %d; a duração é a média."), a.seconds(l.MinMs), a.seconds(l.MaxMs), l.Period)
		}
		ws = append(ws, T(th, msg).Sz(SmallText).C(ColMuted).Wrapping().W())
	}
	ws = append(ws, Row(4, dps...))
	if cv.MainDPS > 0 && cv.DPS > 0 {
		main := a.T("Ataque básico")
		if sk := a.V.Catalog().Skills[v.D.Atk.Skill]; sk != nil && v.D.Atk.Skill != 0 {
			main = sk.Name.Get(a.Lang)
		}
		pct := (cv.DPS/cv.MainDPS - 1) * 100
		c := ColUp
		if math.Round(pct) < 0 {
			c = ColDown
		}
		ws = append(ws, Row(4,
			B(th, fmt.Sprintf("%+.0f%%", pct)).C(c).W(),
			T(th, fmt.Sprintf(a.T("vs só %s (%s por segundo)"), main, num(cv.MainDPS))).C(ColMuted).W(),
		))
	}
	kill := func(x *view.CycleView) string {
		if x.KillUses == 0 {
			return a.T("não mata")
		}
		if x.KillUses == 1 && x.KillMs == 0 {
			return a.T("1 uso, na hora")
		}
		if x.KillUses == 1 {
			return fmt.Sprintf(a.T("%s (1 uso)"), a.seconds(x.KillMs))
		}
		return fmt.Sprintf(a.T("%s (%d usos)"), a.seconds(x.KillMs), x.KillUses)
	}
	killRow := []layout.Widget{label("Mata o alvo em"), B(th, kill(cv)).W()}
	if ccv != nil && (ccv.KillMs != cv.KillMs || ccv.KillUses != cv.KillUses) {
		c := betterColor(float64(cv.KillMs), float64(ccv.KillMs), true)
		if cv.KillUses == 0 || ccv.KillUses == 0 {
			c = betterColor(float64(ccv.KillUses), float64(cv.KillUses), false)
		}
		killRow = append(killRow, arrow, B(th, kill(ccv)).C(c).W())
	}
	ws = append(ws, Row(4, killRow...))
	if cv.SP > 0 && cv.LapMs > 0 {
		ws = append(ws, Row(4, label("SP por volta"), B(th, strconv.Itoa(cv.SP)).W(),
			T(th, "("+a.decimal(float64(cv.SP)*1000/cv.LapMs)+"/s)").C(ColMuted).W()))
	}
	return Box{Bg: ColHover, Line: ColSelect, Radius: 3, Pad: Inset(8, 10, 8, 10)}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return Col(2, ws...)(gtx)
	})
}

// cycleTints color the steps on the time line, one per skill of the cycle.
func cycleTints() []color.NRGBA {
	if dark {
		return []color.NRGBA{plain(0x2f5b9a), plain(0x3f6b2e), plain(0x7a5a22), plain(0x5e3a78), plain(0x23676e), plain(0x7a3046)}
	}
	return []color.NRGBA{plain(0xb9d2ff), plain(0xc9e3b0), plain(0xf2d29b), plain(0xe3c4ee), plain(0xbfeaf3), plain(0xf3c1cf)}
}

// cycleWaitColors are the waiting's: the fill, its line and the text.
func cycleWaitColors() (bg, line, ink color.NRGBA) {
	if dark {
		return plain(0x4a3214), plain(0x8a5a1c), plain(0xf3d3a6)
	}
	return plain(0xfff1dc), plain(0xf0c48a), plain(0x7a4206)
}

// cycleBar is a lap on a time line: each step a block as wide as the time
// it takes, numbered, its skill's color; the waiting before it hatched.
func (a *App) cycleBar(gtx C, cv *view.CycleView) D {
	th := a.Th
	total := 0
	for _, st := range cv.Steps {
		total += st.Ms()
	}
	head := func(gtx C) D {
		left := fmt.Sprintf(a.T("Uma volta, %s"), a.seconds(total))
		right := a.T("sem tempo parado")
		if cv.IdleMs > 0 {
			right = fmt.Sprintf(a.T("parado %s (%d%%)"), a.seconds(cv.IdleMs), int(math.Round(float64(cv.IdleMs)*100/float64(max(total, 1)))))
		}
		return layout.Flex{}.Layout(gtx,
			layout.Flexed(1, T(th, left).Sz(SmallText).C(ColLabel).W()),
			layout.Rigid(T(th, right).Sz(SmallText).C(ColLabel).W()),
		)
	}
	bar := func(gtx C) D {
		w, h := gtx.Constraints.Max.X, gtx.Dp(22)
		if total <= 0 {
			return D{Size: image.Pt(w, h)}
		}
		tints := cycleTints()
		tint := map[int]color.NRGBA{}
		wait, waitLine, _ := cycleWaitColors()
		x := 0
		at := 0
		for i, st := range cv.Steps {
			if st.Missing {
				continue
			}
			if _, ok := tint[st.Skill]; !ok {
				tint[st.Skill] = tints[len(tint)%len(tints)]
			}
			seg := func(ms int, fill color.NRGBA, hatch bool, label string) {
				at += ms
				x1 := int(math.Round(float64(at) * float64(w) / float64(total)))
				r := image.Rect(x, 0, x1, h)
				Fill(gtx, r, fill)
				if hatch {
					for sx := r.Min.X - h; sx < r.Max.X; sx += gtx.Dp(6) {
						for y := 0; y < h; y++ {
							px := sx + y
							if px >= r.Min.X && px < r.Max.X {
								Fill(gtx, image.Rect(px, y, px+1, y+1), waitLine)
							}
						}
					}
				}
				if label != "" && r.Dx() >= gtx.Dp(12) {
					g := gtx
					g.Constraints = layout.Exact(r.Size())
					st := op.Offset(r.Min).Push(gtx.Ops)
					layout.Center.Layout(g, B(th, label).Sz(TinyText).C(ColText).W())
					st.Pop()
				}
				if x > 0 {
					Fill(gtx, image.Rect(x, 0, x+1, h), ColPanel)
				}
				x = x1
			}
			if st.WaitMs > 0 {
				seg(st.WaitMs, wait, true, "")
			}
			seg(st.CastMs+st.DelayMs, tint[st.Skill], false, strconv.Itoa(i+1))
		}
		Border(gtx, image.Rect(0, 0, w, h), ColListBorder, 1, 3)
		return D{Size: image.Pt(w, h)}
	}
	return Col(3, head, bar)(gtx)
}

// cycleSteps lists the steps: the skill, what its time is made of, its
// damage and its time, with buttons to move it or take it out.
func (a *App) cycleSteps(gtx C, cv *view.CycleView) D {
	th, s := a.Th, &a.cycle
	_, _, waitInk := cycleWaitColors()
	small := func(label string, cl *widget.Clickable, off bool) layout.Widget {
		return func(gtx C) D { return Button{Label: label, Disabled: off, MinWidth: 22}.Layout(gtx, th, cl) }
	}
	row := func(i int, st view.CycleStep) layout.Widget {
		return func(gtx C) D {
			return Inset(4, 6, 4, 6).Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				name := st.Name
				if st.Level > 0 {
					name += " " + a.T("Nv.") + " " + strconv.Itoa(st.Level)
				}
				var info layout.Widget
				var right layout.Widget = Gap(0, 0)
				if st.Missing {
					info = T(th, a.T("não aprendida ou sem dano: fica fora da volta")).Sz(SmallText).C(ColMuted).Wrapping().W()
				} else {
					var parts []string
					if st.CastMs > 0 {
						parts = append(parts, a.T("conj.")+" "+a.seconds(st.CastMs))
					} else {
						parts = append(parts, a.T("sem conj."))
					}
					if st.AfterMs > 0 {
						parts = append(parts, a.T("pós")+" "+a.seconds(st.AfterMs))
					}
					parts = append(parts, a.T("vel. atq")+" "+a.seconds(st.MotionMs))
					// The waiting on a line of its own: the times wrap in
					// the narrow column, the waiting must not be cut.
					lines := []layout.Widget{T(th, strings.Join(parts, " · ")).Sz(SmallText).C(ColLabel).Wrapping().W()}
					if st.WaitMs > 0 {
						lines = append(lines, B(th, a.T("espera recarga")+" "+a.seconds(st.WaitMs)).Sz(SmallText).C(waitInk).W())
					}
					info = Col(1, lines...)
					right = func(gtx C) D {
						return layout.E.Layout(gtx, Col(1,
							func(gtx C) D {
								return layout.E.Layout(gtx, B(th, view.FmtInt(int64(math.Round(st.Expected)))).C(ColTitleText).W())
							},
							func(gtx C) D { return layout.E.Layout(gtx, T(th, a.seconds(st.Ms())).Sz(SmallText).C(ColMuted).W()) },
						))
					}
				}
				line := func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Dp(16)
							return layout.E.Layout(gtx, T(th, strconv.Itoa(i+1)).Sz(SmallText).C(ColMuted).W())
						}),
						layout.Rigid(Gap(6, 0)),
						layout.Rigid(func(gtx C) D { return a.Icons.Icon(gtx, view.SkillIcon(st.Skill), 24) }),
						layout.Rigid(Gap(6, 0)),
						layout.Flexed(1, Col(2, B(th, name).Lines(1).W(), info)),
						layout.Rigid(Gap(6, 0)),
						layout.Rigid(right),
						layout.Rigid(Gap(6, 0)),
						layout.Rigid(Row(2,
							small("↑", &s.up[i], i == 0),
							small("↓", &s.down[i], i == len(cv.Steps)-1),
							small("×", &s.del[i], false),
						)),
					)
				}
				// Under the whole step: beside the damage they do not fit.
				if w := a.partsRow(st.Skill, st.Parts, &s.parts[i]); w != nil {
					return Col(3, line, func(gtx C) D { return Inset(0, 0, 0, 52).Layout(gtx, w) })(gtx)
				}
				return line(gtx)
			})
		}
	}
	return Box{Bg: ColPanel, Line: ColListBorder, Radius: 3}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		var ws []layout.Widget
		for i, st := range cv.Steps {
			if i > 0 {
				ws = append(ws, func(gtx C) D {
					Fill(gtx, image.Rect(0, 0, gtx.Constraints.Max.X, 1), ColBodyAlt)
					return D{Size: image.Pt(gtx.Constraints.Max.X, 1)}
				})
			}
			ws = append(ws, row(i, st))
		}
		return Col(0, ws...)(gtx)
	})
}

// cycleAdd is the list of attacks to add: the learned damaging skills and
// the basic attack, the most damage first, with a search. A click puts the
// attack at the end of the cycle; the list stays open for the next one.
func (a *App) cycleAdd(gtx C, cv *view.CycleView) D {
	th, s := a.Th, &a.cycle
	if s.opts == nil {
		s.opts = map[int]*widget.Clickable{}
	}
	q := gamedata.Normalize(s.q.Text())
	var shown []view.CycleOption
	for _, o := range cv.Options {
		if q == "" || strings.Contains(gamedata.Normalize(o.Name), q) {
			shown = append(shown, o)
		}
	}
	for _, o := range cv.Options {
		cl := s.opts[o.Skill]
		if cl == nil {
			cl = new(widget.Clickable)
			s.opts[o.Skill] = cl
		}
		if cl.Clicked(gtx) {
			id := o.Skill
			a.editCycle(func(c []int) []int { return append(c, id) })
			name := o.Name
			if id != 0 {
				name += " " + a.T("Nv.") + " " + strconv.Itoa(o.Level)
			}
			s.added, s.addedAt = fmt.Sprintf(a.T("Passo %d adicionado ao ciclo: %s"), len(a.Build().Cycle), name), time.Time{}
		}
	}
	head := func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, Col(1,
				B(th, fmt.Sprintf(a.T("Adicionar passo %d"), len(cv.Steps)+1)).C(ColTitleText).W(),
				T(th, a.T("Entra no fim da sequência; depois use ↑ ↓ para mudar o lugar.")).Sz(SmallText).C(ColMuted).Wrapping().W(),
			)),
			layout.Rigid(Gap(6, 0)),
			layout.Rigid(func(gtx C) D { return Button{Label: a.T("Voltar")}.Layout(gtx, th, &s.add) }),
		)
	}
	search := func(gtx C) D {
		s.q.Hint = a.T("Buscar skill…")
		dd, _, _ := s.q.Layout(gtx, th, 0)
		return dd
	}
	cols := func(gtx C) D {
		return Inset(0, 6, 0, 6).Layout(gtx, func(gtx C) D {
			return layout.Flex{}.Layout(gtx,
				layout.Flexed(1, T(th, a.T("Skills de dano do build, a mais forte primeiro")).Sz(SmallText).C(ColLabel).W()),
				layout.Rigid(T(th, a.T("dano por uso · recarga")).Sz(SmallText).C(ColLabel).W()),
			)
		})
	}
	item := func(o view.CycleOption) layout.Widget {
		return func(gtx C) D {
			cl := s.opts[o.Skill]
			return cl.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				m := op.Record(gtx.Ops)
				dd := Inset(4, 6, 4, 6).Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					name := o.Name
					if o.Skill != 0 {
						name += " " + a.T("Nv.") + " " + strconv.Itoa(o.Level)
					}
					cd := "—"
					if o.CooldownMs > 0 {
						cd = a.seconds(o.CooldownMs)
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D { return a.Icons.Icon(gtx, view.SkillIcon(o.Skill), 24) }),
						layout.Rigid(Gap(8, 0)),
						layout.Flexed(1, T(th, name).Lines(1).W()),
						layout.Rigid(Gap(6, 0)),
						layout.Rigid(B(th, view.FmtInt(int64(math.Round(o.Expected)))).C(ColTitleText).W()),
						layout.Rigid(func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Dp(52)
							return layout.E.Layout(gtx, T(th, cd).Sz(SmallText).C(ColLabel).W())
						}),
					)
				})
				call := m.Stop()
				if cl.Hovered() {
					Fill(gtx, image.Rectangle{Max: dd.Size}, ColHover)
				}
				call.Add(gtx.Ops)
				pointerCursor(gtx, dd.Size)
				return dd
			})
		}
	}
	list := func(gtx C) D {
		if len(shown) == 0 {
			return T(th, a.T("Nenhuma skill encontrada.")).C(ColMuted).W()(gtx)
		}
		return Box{Bg: ColPanel, Line: ColListBorder, Radius: 3}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			var ws []layout.Widget
			for i, o := range shown {
				if i > 0 {
					ws = append(ws, func(gtx C) D {
						Fill(gtx, image.Rect(0, 0, gtx.Constraints.Max.X, 1), ColBodyAlt)
						return D{Size: image.Pt(gtx.Constraints.Max.X, 1)}
					})
				}
				ws = append(ws, item(o))
			}
			return Col(0, ws...)(gtx)
		})
	}
	// The step just added, in green under the title, for a moment.
	added := func(gtx C) D {
		if s.added == "" {
			return D{}
		}
		if s.addedAt.IsZero() {
			s.addedAt = gtx.Now
		}
		end := s.addedAt.Add(addedFor)
		if !gtx.Now.Before(end) {
			s.added = ""
			return D{}
		}
		gtx.Execute(op.InvalidateCmd{At: end})
		green := rgb(0x2e7d32) // the same in the dark theme (dark.go)
		return Box{Bg: green, Line: green, Radius: 3, Pad: Inset(5, 8, 5, 8)}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return B(th, s.added).C(rgb(0xffffff)).Wrapping().W()(gtx)
		})
	}
	return Col(6, head, added, search, cols, list,
		T(th, a.T("Só as skills que dão dano e que o build aprendeu, no nível aprendido. A mesma skill pode entrar mais de uma vez; se a recarga ainda não acabou, o passo espera.")).Sz(SmallText).C(ColMuted).Wrapping().W(),
	)(gtx)
}
