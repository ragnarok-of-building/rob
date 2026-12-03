package ui

import (
	"fmt"
	"strings"

	"gioui.org/layout"
	"gioui.org/widget"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/view"
)

// ---- Fase do servidor ----
//
// A build runs on LATAM as it is or on a later phase LATAM takes from kRO
// (260/55 and the rebalance after LATAM's). The Informações Básicas window
// picks it; while a phase is on, the Resumo says the numbers are a preview.
// The other phase can be compared with the build's own: the Resumo's
// arrows, as with the equipment window's comparison (cmpState.phase).

type phaseState struct {
	sel                     Select
	cmp                     widget.Clickable // Informações Básicas: compare with the other phase
	toCmp, back, use, clear widget.Clickable // the Resumo's banner
	src                     Hoverable
	list                    Details
	rows                    []view.PhaseSkill // what the phase changes for the class
	rowsAt                  string            // build + phase + language they are for
}

// otherPhase is the phase the build is not on: the next one on LATAM,
// LATAM on a phase.
func otherPhase(cur string) string {
	if cur != "" {
		return ""
	}
	return calc.PhaseKRO2212
}

// phaseName is a phase's name in the selector; phaseShort its short one
// ("LATAM atual", "Prévia 260/55").
func (a *App) phaseName(id string) string {
	if p := calc.PhaseByID(id); p != nil {
		return a.T(p.Label)
	}
	return ""
}

func (a *App) phaseShort(id string) string {
	if id == "" {
		return a.T("LATAM atual")
	}
	if p := calc.PhaseByID(id); p != nil {
		return a.T(p.Short)
	}
	return id
}

// setPhase moves the build to a phase (Ctrl+Z undoes it); a comparison
// with that same phase ends.
func (a *App) setPhase(id string) {
	b := a.Build()
	if b.Phase == id {
		return
	}
	if p := a.ecmp.phase; p != nil && *p == id {
		a.clearPhaseCompare()
	}
	a.SetBuild(a.V.OnPhase(b, id))
	if id == "" {
		a.Say(a.T("De volta ao LATAM atual."), false)
	} else {
		a.Say(fmt.Sprintf(a.T("Simulando: %s."), a.phaseName(id)), false)
	}
}

// comparePhase compares the build with itself on another phase.
func (a *App) comparePhase(id string) {
	a.ecmp.phase = &id
	a.markCompare()
	a.Say(fmt.Sprintf(a.T("Comparando com %s: veja o Resumo."), a.phaseShort(id)), false)
}

// clearPhaseCompare ends the phase comparison (the equipment one stays).
func (a *App) clearPhaseCompare() {
	s := &a.ecmp
	if len(s.open) == 0 {
		a.clearCompare()
		return
	}
	s.phase = nil
	a.markCompare()
}

// phaseChip is the amber mark of a preview ("PRÉVIA 260/55").
func (a *App) phaseChip(text string) layout.Widget {
	return func(gtx C) D {
		return Box{Bg: ColCompare, Radius: 2, Pad: Inset(1, 5, 1, 5)}.Layout(gtx, B(a.Th, text).Sz(SmallText).C(ColOnFill).W())
	}
}

// phaseTag is the mark next to the class name while the build is on a
// phase; nil on LATAM.
func (a *App) phaseTag(b calc.Build) layout.Widget {
	if b.Phase == "" {
		return nil
	}
	return a.phaseChip(strings.ToUpper(a.phaseShort(b.Phase)))
}

// phaseRow is the Informações Básicas' Servidor selector, with a button
// that compares with the other phase in the Resumo. Only the fourth
// classes change with a phase: the others see it only while on one.
func (a *App) phaseRow(v view.BuildView) layout.Widget {
	b := v.Build
	if b.Phase == "" && (v.Job == nil || !v.Job.Fourth) {
		return nil
	}
	th, s := a.Th, &a.phase
	return func(gtx C) D {
		var opts []Option
		desc := map[string]string{}
		for _, p := range view.PhaseOptions() {
			opts = append(opts, Option{p.ID, a.T(p.Label)})
			desc[p.ID] = a.T(p.Desc)
		}
		s.sel.Tip = func(id string) layout.Widget {
			return func(gtx C) D {
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(300))
				return TipBox(gtx, Col(2, B(th, a.phaseName(id)).Wrapping().W(), T(th, desc[id]).Wrapping().W()))
			}
		}
		other := otherPhase(b.Phase)
		if s.cmp.Clicked(gtx) {
			if p := a.ecmp.phase; p != nil && *p == other {
				a.clearPhaseCompare()
			} else {
				a.comparePhase(other)
			}
		}
		on := a.ecmp.phase != nil
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(T(th, a.T("Servidor")).C(ColLabel).W()),
			layout.Rigid(Gap(4, 0)),
			layout.Flexed(1, func(gtx C) D {
				d, id, ok := s.sel.Layout(gtx, th, a.Desk, opts, b.Phase, 0)
				if ok {
					a.setPhase(id)
				}
				return d
			}),
			layout.Rigid(Gap(4, 0)),
			layout.Rigid(func(gtx C) D {
				d := Button{Label: "↔", Bold: on}.Layout(gtx, th, &s.cmp)
				if s.cmp.Hovered() {
					tip := fmt.Sprintf(a.T("Comparar com %s no Resumo"), a.phaseShort(other))
					if on {
						tip = a.T("Parar a comparação de fase")
					}
					a.Desk.ShowTip(func(gtx C) D { return TipBox(gtx, T(th, tip).W()) })
				}
				return d
			}),
		)
	}
}

// phaseBanner is the Resumo's notice while the build is on a phase (a
// preview, not LATAM's damage) or compared with another; nil otherwise.
func (a *App) phaseBanner(v view.BuildView) layout.Widget {
	b := v.Build
	cmp := a.ecmp.phase
	if b.Phase == "" && cmp == nil {
		return nil
	}
	th, s := a.Th, &a.phase
	shown := b.Phase // the phase whose changes the list shows
	if shown == "" {
		shown = *cmp
	}
	return func(gtx C) D {
		switch {
		case s.back.Clicked(gtx):
			a.setPhase("")
			return D{}
		case s.toCmp.Clicked(gtx):
			a.comparePhase(otherPhase(b.Phase))
		case s.use.Clicked(gtx):
			if p := a.ecmp.phase; p != nil {
				id := *p
				a.clearPhaseCompare()
				a.setPhase(id)
			}
			return D{}
		case s.clear.Clicked(gtx):
			a.clearPhaseCompare()
			return D{}
		}
		var ws []layout.Widget
		if b.Phase != "" {
			ws = append(ws,
				Row(6, a.phaseChip(a.T("PRÉVIA")), B(th, a.phaseName(b.Phase)).C(ColCompare).Wrapping().W()),
				func(gtx C) D {
					d, hover := s.src.Layout(gtx, T(th, a.T("Não é o dano do LATAM de hoje: fórmulas e tempos do kRO, pelo latam-ro-calc. Passe o mouse para ver as fontes.")).C(ColLabel).Wrapping().W())
					if hover {
						a.Desk.ShowTip(func(gtx C) D { return a.phaseSources(gtx, b.Phase) })
					}
					return d
				},
			)
		}
		btn := func(cl *widget.Clickable, label string, bold bool) layout.Widget {
			return func(gtx C) D { return Button{Label: label, Bold: bold}.Layout(gtx, th, cl) }
		}
		if cmp != nil {
			ws = append(ws, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, B(th, "↔ "+fmt.Sprintf(a.T("Comparando com %s"), a.phaseShort(*cmp))).C(ColCompare).Wrapping().W()),
					layout.Rigid(Gap(6, 0)),
					layout.Rigid(btn(&s.use, a.T("Usar esta fase"), true)),
					layout.Rigid(Gap(4, 0)),
					layout.Rigid(btn(&s.clear, a.T("Limpar")+" ×", false)),
				)
			})
		} else {
			ws = append(ws, Row(4,
				btn(&s.toCmp, "↔ "+fmt.Sprintf(a.T("Comparar com %s"), a.phaseShort(otherPhase(b.Phase))), false),
				btn(&s.back, a.T("Voltar ao LATAM atual"), false),
			))
		}
		ws = append(ws, func(gtx C) D {
			title := fmt.Sprintf(a.T("O que muda para %s"), v.JobName)
			return s.list.Layout(gtx, th, title, false, func(gtx C) D { return a.phaseChanges(gtx, v, shown) })
		})
		return Box{Bg: ColCompareBg, Line: ColCompare, Radius: 3, Pad: Inset(6, 8, 6, 8)}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return Col(5, ws...)(gtx)
		})
	}
}

// phaseSources is the tooltip with where a phase's numbers come from.
func (a *App) phaseSources(gtx C, id string) D {
	th := a.Th
	p := calc.PhaseByID(id)
	if p == nil {
		return D{}
	}
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(420))
	ws := []layout.Widget{B(th, a.T("Fontes")).W()}
	for _, s := range p.Sources {
		ws = append(ws, T(th, s).Sz(SmallText).Wrapping().W())
	}
	return TipBox(gtx, Col(2, ws...))
}

// phaseChanges lists the class's skills the phase changes: % on LATAM ->
// on the phase, and the times that change. Measured again only when the
// build changes.
func (a *App) phaseChanges(gtx C, v view.BuildView, phase string) D {
	th, s := a.Th, &a.phase
	at := v.Code + "|" + phase + "|" + a.Lang
	if at != s.rowsAt {
		s.rows, s.rowsAt = a.V.PhaseSkills(v.Build, phase, a.Lang), at
	}
	if len(s.rows) == 0 {
		return T(th, a.T("Nada muda para esta classe nessa fase.")).C(ColMuted).Wrapping().Layout(gtx)
	}
	ws := []layout.Widget{T(th, fmt.Sprintf(a.T("%s → %s · no nível da build (as não aprendidas no máximo)"),
		a.T("LATAM atual"), a.phaseShort(phase))).Sz(SmallText).C(ColMuted).Wrapping().W()}
	for _, r := range s.rows {
		col := ColText
		switch {
		case r.Up:
			col = ColUp
		case r.Down:
			col = ColDown
		}
		lv := a.T(fmt.Sprintf("Nv. %d", r.Level))
		if !r.Learned {
			lv += " · " + a.T("não aprendida")
		}
		lines := []layout.Widget{
			Row(4, B(th, r.Name).W(), T(th, lv).Sz(SmallText).C(ColMuted).W()),
			Row(4, T(th, r.Latam).W(), T(th, "→").C(ColMuted).W(), B(th, r.Phase).C(col).W()),
		}
		if r.TLatam != "" {
			lines = append(lines, T(th, r.TLatam+" → "+r.TPhase).Sz(SmallText).C(ColLabel).Wrapping().W())
		}
		ws = append(ws, Col(1, lines...))
	}
	return Col(5, ws...)(gtx)
}
