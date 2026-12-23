package calc

// The Hiperaprendiz's skills that hit in two ways, checked hit by hit on a
// recording of 2026-12-23 (Nv 249, Chuva de Meteoritos Nv 10, Esquife
// Congelante Nv 8, Zona Gravitacional Nv 5, Anjo da Magia on): the averages
// of each kind of hit come within 3% of the calculator's, the Zona's
// continuous hits within 10%.
//
// This file's init runs after latam_wiki.go's (file name order).

func init() {
	const hn = "JT_HYPER_NOVICE"
	once := func(int) int { return 1 }

	// Chuva de Meteoritos: 3 to 6 meteors, one every 0.5 s, each on a random
	// cell up to 3 cells from the target cell (19 casts recorded); each hits
	// 5x5 cells as it falls and 7x7 (Nv 8+: 9x9) 0.3 s later. A target in
	// the middle takes every explosion and the falls up to 2 cells away: 25
	// of the 49 cells.
	const rain = "HN_METEOR_STORM_BUSTER"
	meteors := func(lv int) int { return 3 + (max(lv, 1)-1)/3 }
	fall, boom := lineOf(hn, rain, "Queda"), lineOf(hn, rain, "Explosão")
	withTotal(hn, rain,
		Part{Name: "Quedas", F: fall, Max: meteors, Def: func(lv int) int { return (meteors(lv)*25 + 24) / 49 }},
		Part{Name: "Explosões", F: boom, Max: meteors})
	for _, v := range latamByJob[hn][rain].Alts {
		v.Partial = "" // one meteor, as its name says
	}

	// Esquife Congelante: the sphere hits once, then explodes every 0.3 s.
	// The passive adds 3% per level (client), not 5%. The explosions leave
	// Geladinho on the target first: 15% less Water resistance, not on
	// bosses (recording: 1.12 to 1.13 above the calculator without it).
	const frost = "HN_JACK_FROST_NOVA"
	for _, v := range latamByJob[hn][frost].Variants() {
		if v.Variant != "Explosão" {
			continue
		}
		v.Ratio = func(in FormulaInput) float64 {
			return genRebalance_hyper(in, 400+float64(in.Lv)*(500+float64(in.LearnName("Self Study Sorcery"))*3)+in.T(SPL)*4, true, 1.7, 1, 0)
		}
		v.Taken = func(in FormulaInput) (string, int) {
			if m := in.Monster; m == nil || m.MVP || m.Class == "Boss" {
				return "", 0
			}
			return "Geladinho no alvo", 15
		}
	}
	blasts := latamByJob[hn][frost].Hits
	withTotal(hn, frost,
		Part{Name: "Esfera", F: lineOf(hn, frost, "Inicial"), Max: once},
		Part{Name: "Explosões", F: lineOf(hn, frost, "Explosão"), Max: func(lv int) int { return blasts(FormulaInput{Lv: lv}) }})

	// Zona Gravitacional: the zone hits once, then every 0.5 s for 5 s.
	const zone = "HN_GROUND_GRAVITATION"
	withTotal(hn, zone,
		Part{Name: "Zona", F: lineOf(hn, zone, "Zona (1º dano)"), Max: once},
		Part{Name: "Contínuos", F: lineOf(hn, zone, "Gravidade (contínuo)"), Max: func(int) int { return 10 }})
}
