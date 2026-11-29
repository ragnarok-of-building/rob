package ui

import (
	"gioui.org/layout"
	"gioui.org/widget"
)

// The project's links on the Sobre tab.
const (
	repoURL   = "https://github.com/ragnarok-of-building/rob"
	issuesURL = repoURL + "/issues"
	kofiURL   = "https://ko-fi.com/loonguinho"
	// discordUser: Discord has no link to a person's DM, so the button
	// copies the username to add.
	discordUser = "Loonguinho"
)

type aboutState struct {
	repo, issues, kofi, discord widget.Clickable
}

// openLink opens a link in a new browser tab; where the host cannot (or
// the browser blocks it) the link goes to the clipboard instead.
func (a *App) openLink(gtx C, url string) {
	if a.OpenURL != nil && a.OpenURL(url) {
		return
	}
	a.copyText(gtx, url, a.T("Link copiado: ")+url)
}

// aboutBody is the Sobre tab: what the simulator is, its code, the
// donations, the sources it is built on and that it is a fan tool.
func (a *App) aboutBody(gtx C) D {
	th, s := a.Th, &a.about
	for _, l := range []struct {
		cl  *widget.Clickable
		url string
	}{{&s.repo, repoURL}, {&s.issues, issuesURL}, {&s.kofi, kofiURL}} {
		if l.cl.Clicked(gtx) {
			a.openLink(gtx, l.url)
		}
	}
	if s.discord.Clicked(gtx) {
		a.copyText(gtx, discordUser, a.T("Usuário do Discord copiado: ")+discordUser)
	}
	text := func(t string) layout.Widget { return T(th, a.T(t)).Wrapping().W() }
	muted := func(t string) layout.Widget { return T(th, a.T(t)).Sz(SmallText).C(ColMuted).Wrapping().W() }
	sec := func(t string) layout.Widget { return Col(2, B(th, a.T(t)).C(ColTitleText).W(), Sep) }
	version := a.Version
	if version == "" {
		version = "dev"
	}

	intro := func(gtx C) D {
		return card(gtx, Col(6,
			Row(8, B(th, "Ragnarok of Building").Sz(16).C(ColTitleText).W(),
				T(th, a.T("versão")+" "+version).Sz(SmallText).C(ColMuted).W()),
			text("Simulador de builds do Ragnarok Online LATAM: atributos, equipamentos, buffs e o dano de cada habilidade contra o alvo, com as fórmulas do servidor."),
			text("É gratuito e de código aberto. Erros de dano, itens faltando e sugestões podem ser mandados nas Issues do GitHub ou no Discord."),
			Row(6,
				func(gtx C) D { return Button{Label: a.T("Código no GitHub")}.Layout(gtx, th, &s.repo) },
				func(gtx C) D { return Button{Label: a.T("Reportar um erro / sugerir")}.Layout(gtx, th, &s.issues) },
			),
			Row(6, T(th, a.T("Contato no Discord:")).C(ColLabel).W(), B(th, discordUser).W(),
				func(gtx C) D {
					d := Button{Label: a.T("Copiar usuário"), Tint: plain(0x5865f2), Ink: plain(0xffffff)}
					if dark {
						d.Tint = plain(0x4752c4)
					}
					return d.Layout(gtx, th, &s.discord)
				}),
		))
	}
	donate := func(gtx C) D {
		kofi := Button{Label: a.T("Apoiar no Ko-fi"), Bold: true, Tint: plain(0xff5e5b), Ink: plain(0xffffff)}
		if dark {
			kofi.Tint = plain(0xc8413f)
		}
		return card(gtx, Col(6,
			sec("Apoie o projeto"),
			text("O simulador é e sempre vai ser gratuito, sem nada bloqueado. Se ele te ajudou, uma doação ajuda a manter o tempo de desenvolvimento e as atualizações a cada patch."),
			func(gtx C) D { return kofi.Layout(gtx, th, &s.kofi) },
			muted("O Ko-fi aceita cartão e PayPal, de qualquer país."),
		))
	}
	credits := func(gtx C) D {
		row := func(name, what string) layout.Widget {
			return func(gtx C) D {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(Fixed(130, B(th, name).W())),
					layout.Flexed(1, T(th, a.T(what)).Wrapping().W()),
				)
			}
		}
		return card(gtx, Col(4,
			sec("Créditos e fontes"),
			row("RO LATAM", "Itens, habilidades, descrições e ícones lidos dos arquivos do cliente."),
			row("rAthena", "Mecânicas, scripts de itens e tabelas de classes (GPL-3.0)."),
			row("latam-ro-calc", "Fórmulas de dano das habilidades e monstros do LATAM (MIT)."),
			row("bROWiki", "Correções de fórmulas do rebalanceamento."),
			row("Gio", "A interface (MIT / Unlicense)."),
		))
	}
	notice := func(gtx C) D {
		return card(gtx, Col(3,
			muted("Ferramenta de fãs, sem afiliação com a Gravity ou com a operadora do RO LATAM."),
			muted("Ragnarok Online © Gravity Co., Ltd. & Lee Myoungjin. Nomes, ícones e imagens do jogo pertencem aos seus donos."),
		))
	}
	return Col(10, intro, donate, credits, notice)(gtx)
}
