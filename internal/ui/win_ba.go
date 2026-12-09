package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/widget"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/view"
)

// The "Melhores BAs" window: the best random options of a worn item, alone
// at each position and in pairs, by a goal (damage, damage per second,
// after-cast delay, cast, ASPD...). It searches again whenever the build,
// the piece, the goal or "manter" change.

type baState struct {
	slot, goal       Select
	slotVal, goalVal string
	keep             Checkbox
	noKeep           bool // the other positions start empty, not as worn
	busy             bool
	ran              string // the search the result is for (see baKey)
	res              *view.BAResult
	apply            map[string]*widget.Clickable
	more             [8]widget.Clickable
	showAll          [8]bool
}

// baShown is how many rolls of each position show before "ver todas".
const baShown = 3

// openBA opens the window on the slot's item.
func (a *App) openBA(slot string) {
	a.ba.slotVal = slot
	if !a.wBA.Open {
		a.Desk.Toggle(a.wBA)
	}
	a.Desk.Raise(a.wBA)
}

// baKey names a search: the build's revision and the choices.
func (a *App) baKey() string {
	s := &a.ba
	return fmt.Sprintf("%d|%s|%s|%v|%s", a.rev, s.slotVal, s.goalVal, s.noKeep, a.Lang)
}

// runBA searches again when the build or the choices changed.
func (a *App) runBA() {
	s := &a.ba
	a.mu.Lock()
	key := a.baKey()
	if s.busy || s.ran == key || s.slotVal == "" || !a.ready {
		a.mu.Unlock()
		return
	}
	s.busy, s.ran = true, key
	b, lang, slot, goal, keep := a.b.Clone(), a.Lang, s.slotVal, s.goalVal, !s.noKeep
	a.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res := a.V.BestOpts(ctx, b, slot, goal, keep, lang)
		a.mu.Lock()
		s.res, s.busy = &res, false
		a.mu.Unlock()
		if a.Invalidate != nil {
			a.Invalidate()
		}
	}()
}

// baPickKey names a pick's Aplicar button.
func baPickKey(p view.BAPick) string {
	var k []string
	for _, r := range p.Rolls {
		k = append(k, fmt.Sprintf("%d:%d:%d", r.Pos, r.ID, r.Value))
	}
	return strings.Join(k, ",")
}

func (a *App) baBody(gtx C) D {
	th, s := a.Th, &a.ba
	if s.apply == nil {
		s.apply = map[string]*widget.Clickable{}
	}
	v := a.View()
	slots := a.V.BASlots(v.Build, a.Lang)
	if s.goalVal == "" {
		s.goalVal = view.GoalDamage
	}
	found := false
	for _, sl := range slots {
		found = found || sl[0] == s.slotVal
	}
	if len(slots) == 0 {
		return T(th, a.T("Nenhum item equipado tem bônus aleatórios com faixa conhecida.")).C(ColMuted).Wrapping().W()(gtx)
	}
	// An item whose ranges are not known (opened from its editor) says so;
	// otherwise the first piece that has them.
	unknown := ""
	if !found {
		if it := a.V.Catalog().Items[v.Build.Equip[s.slotVal].Item]; s.slotVal != "" && it != nil {
			unknown = it.Name.Get(a.Lang)
		}
		s.slotVal = slots[0][0]
	}
	a.runBA()
	a.mu.Lock()
	res, busy := s.res, s.busy
	a.mu.Unlock()

	// Aplicar.
	if res != nil && res.Slot == s.slotVal {
		picks := append([]view.BAPick{}, res.Combos...)
		for _, p := range res.Positions {
			picks = append(picks, p.Picks...)
		}
		for _, p := range picks {
			if cl := s.apply[baPickKey(p)]; cl != nil && cl.Clicked(gtx) {
				a.Edit(func(b *calc.Build) { *b = a.V.ApplyBA(*b, res.Slot, p) })
				a.Say(a.T("BAs aplicadas: ")+baRolls(p), false)
			}
		}
	}

	slotOpts := make([]Option, len(slots))
	for i, sl := range slots {
		slotOpts[i] = Option{sl[0], sl[1] + " · " + sl[2]}
	}
	goals := make([]Option, len(view.BAGoals))
	for i, g := range view.BAGoals {
		goals[i] = Option{g[0], a.T(a.goalName(g[1]))}
	}
	kids := []layout.Widget{
		Row(6, T(th, a.T("Peça")).W(), func(gtx C) D {
			d, val, ok := s.slot.Layout(gtx, th, a.Desk, slotOpts, s.slotVal, 300)
			if ok {
				s.slotVal = val
				s.showAll = [8]bool{}
			}
			return d
		}, T(th, a.T("Objetivo")).W(), func(gtx C) D {
			d, val, ok := s.goal.Layout(gtx, th, a.Desk, goals, s.goalVal, 160)
			if ok {
				s.goalVal = val
			}
			return d
		}),
		func(gtx C) D {
			d, toggled := s.keep.Layout(gtx, th, !s.noKeep, a.T("Manter as BAs atuais nas outras posições"))
			if toggled {
				s.noKeep = !s.noKeep
			}
			return d
		},
	}
	if unknown != "" {
		a.Say(fmt.Sprintf(a.T("As faixas dos bônus aleatórios de %s não são conhecidas."), unknown), true)
	}
	if res == nil || res.Slot != s.slotVal {
		kids = append(kids, T(th, a.T("Calculando…")).C(ColMuted).W())
		return Col(6, kids...)(gtx)
	}
	switch {
	case res.NoTarget:
		kids = append(kids, T(th, a.T("Escolha um alvo na janela de dano (Alt+D) primeiro.")).C(ColDown).Wrapping().W())
		return Col(6, kids...)(gtx)
	case res.NoFixed:
		kids = append(kids, T(th, a.T("Escolha na janela de dano (Alt+D) uma habilidade com conjuração fixa.")).C(ColDown).Wrapping().W())
		return Col(6, kids...)(gtx)
	case res.NoRanges:
		kids = append(kids, T(th, a.T("As faixas dos bônus aleatórios deste item não são conhecidas.")).C(ColMuted).Wrapping().W())
		return Col(6, kids...)(gtx)
	}
	head := res.Attack
	if res.Target != "" {
		head += " · " + res.Target
	}
	head += " · " + a.T(a.goalName(goalLabel(res.Goal))) + ": " + res.Base
	if busy {
		head += " · " + a.T("Calculando…")
	}
	kids = append(kids, B(th, head).C(ColTitleText).Wrapping().W())

	row := func(p view.BAPick) layout.Widget {
		cl := s.apply[baPickKey(p)]
		if cl == nil {
			cl = new(widget.Clickable)
			s.apply[baPickKey(p)] = cl
		}
		return func(gtx C) D {
			ws := []layout.FlexChild{
				layout.Flexed(1, T(th, baRolls(p)).Wrapping().W()),
				layout.Rigid(Gap(8, 0)),
			}
			if p.DPS != "" {
				ws = append(ws, layout.Rigid(T(th, "DPS "+p.DPS).Sz(SmallText).C(ColMuted).W()), layout.Rigid(Gap(8, 0)))
			}
			ws = append(ws,
				layout.Rigid(B(th, p.Gain).C(ColUp).W()),
				layout.Rigid(Gap(6, 0)),
				layout.Rigid(func(gtx C) D { return Button{Label: a.T("Aplicar")}.Layout(gtx, th, cl) }),
			)
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ws...)
		}
	}
	sec := func(t string) layout.Widget { return Col(2, B(th, a.T(t)).C(ColTitleText).W(), Sep) }

	combos := []layout.Widget{sec("Melhores combinações de 2")}
	for _, p := range res.Combos {
		combos = append(combos, row(p))
	}
	if len(res.Combos) == 0 {
		msg := "Nenhum par de BAs melhora mais que a melhor BA sozinha."
		if len(res.Positions) < 2 {
			msg = "Este item tem só uma posição de bônus aleatório."
		}
		combos = append(combos, T(th, a.T(msg)).Sz(SmallText).C(ColMuted).Wrapping().W())
	}
	kids = append(kids, func(gtx C) D { return card(gtx, Col(3, combos...)) })

	pos := []layout.Widget{sec("Por posição (cada uma sozinha)")}
	for i, p := range res.Positions {
		i, p := i, p
		cur := p.Current
		if cur == "" {
			cur = "—"
		}
		pos = append(pos, Row(6, B(th, fmt.Sprintf(a.T("Posição %d"), p.Pos+1)).W(),
			T(th, a.T("atual")+": "+cur).Sz(SmallText).C(ColMuted).W()))
		if len(p.Picks) == 0 {
			pos = append(pos, T(th, a.T("Nenhuma BA desta posição melhora.")).Sz(SmallText).C(ColMuted).W())
			continue
		}
		n := len(p.Picks)
		if i < len(s.showAll) && !s.showAll[i] {
			n = min(n, baShown)
		}
		for _, pk := range p.Picks[:n] {
			pos = append(pos, row(pk))
		}
		if i < len(s.more) && len(p.Picks) > baShown {
			label := fmt.Sprintf(a.T("ver todas (%d)"), len(p.Picks))
			if s.showAll[i] {
				label = a.T("ver menos")
			}
			if s.more[i].Clicked(gtx) {
				s.showAll[i] = !s.showAll[i]
			}
			pos = append(pos, func(gtx C) D { return Button{Label: label}.Layout(gtx, th, &s.more[i]) })
		}
	}
	kids = append(kids, func(gtx C) D { return card(gtx, Col(3, pos...)) })

	note := fmt.Sprintf(a.T("Cada BA no valor máximo; uma BA não se repete no item. %d combinações testadas."), res.Tested)
	if res.Partial {
		note += " " + a.T("Tempo esgotado: nem tudo foi testado.")
	}
	kids = append(kids, T(th, note).Sz(SmallText).C(ColMuted).Wrapping().W())
	return Col(8, kids...)(gtx)
}

// baRolls lists a pick's rolls ("ATQ +20 · CRÍT +5").
func baRolls(p view.BAPick) string {
	var t []string
	for _, r := range p.Rolls {
		t = append(t, r.Label)
	}
	return strings.Join(t, " · ")
}

// goalLabel is a BA goal's name.
func goalLabel(goal string) string {
	for _, g := range view.BAGoals {
		if g[0] == goal {
			return g[1]
		}
	}
	return goal
}
