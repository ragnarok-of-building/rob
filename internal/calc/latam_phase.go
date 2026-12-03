package calc

// The next phase's formulas for the skills latam_gen.go cannot translate
// and the LATAM version ports by hand (latam_wiki.go, latam_wiki_2026.go):
// latam-ro-calc's REBALANCE_2026_PATCHES for them, written the same way.
// The generated ones are in latam_phase_gen.go.

func init() {
	bl := func(in FormulaInput) float64 { return float64(in.BaseLv) / 100 }
	lv := func(in FormulaInput) float64 { return float64(in.Lv) }
	eureka := func(in FormulaInput) bool { return in.Active("Research Report") }
	pick := func(c bool, on, off float64) float64 {
		if c {
			return on
		}
		return off
	}

	// Arremessar Escudo: 650 + (2850 + Perícia com Escudo × 50)/Nv + POD × 7
	// + shield weight + refine × 25 (LATAM: 400 + 2300/Nv, × 15, POD × 5,
	// refine × 4).
	regPhase(PhaseKRO2212, "JT_IMPERIAL_GUARD", &SkillFormula{Code: "IG_SHIELD_SHOOTING", Name: "Shield Shooting",
		Melee: meleeNever, Rebalanced: true,
		Ratio: func(in FormulaInput) float64 {
			mastery := float64(in.LearnLv("IG_SHIELD_MASTERY"))
			return (650 + lv(in)*(2850+mastery*50) + in.T(POW)*7 + float64(in.ShieldWt)/10 + float64(in.ShieldRefine)*25) * bl(in)
		}})

	biolo := "JT_BIOLO"
	// Pólen Explosivo: 400 + 550/Nv (Eureka 650/Nv), POD × 7 (× 10), 3 hits
	// (5) — LATAM: 450/Nv (550).
	regPhase(PhaseKRO2212, biolo, &SkillFormula{Code: "BO_EXPLOSIVE_POWDER", Name: "Explosive Powder",
		Melee: meleeAlways, Rebalanced: true,
		Hits: func(in FormulaInput) int { return int(pick(eureka(in), 5, 3)) },
		Ratio: func(in FormulaInput) float64 {
			e := eureka(in)
			return (400 + lv(in)*pick(e, 650, 550) + in.T(POW)*pick(e, 10, 7)) * bl(in)
		}})
	// Espinhos Furiosos: 200 + 300/Nv (Eureka 350 + 300/Nv), POD × 7 (× 10),
	// 3 hits (4); can crit, half the crit damage — LATAM: 250/Nv, Eureka
	// 250 + 300/Nv and 5 hits.
	regPhase(PhaseKRO2212, biolo, &SkillFormula{Code: "BO_MAYHEMIC_THORNS", Name: "Mayhemic Thorns",
		Melee: meleeNever, Rebalanced: true, CanCrit: always, CritDmg: 0.5,
		Hits: func(in FormulaInput) int { return int(pick(eureka(in), 4, 3)) },
		Ratio: func(in FormulaInput) float64 {
			e := eureka(in)
			return (pick(e, 350, 200) + lv(in)*300 + in.T(POW)*pick(e, 10, 7)) * bl(in)
		}})

	// Perfurar em Espiral Máximo: [700 + (800 + Tática Autodidata × 3)/Nv]
	// × size (1,5 small, 1,3 medium, 1,2 large) + POD × 3, Anjo do Poder × 2
	// (latam-ro-calc's hyper(..., false, 2, 1, 5)). The LATAM version
	// follows bROWiki instead (550 + 350/Nv, × 1,5, passive 2/Nv + 10).
	regPhase(PhaseKRO2212, "JT_HYPER_NOVICE", &SkillFormula{Code: "HN_SPIRAL_PIERCE_MAX", Name: "Spiral Pierce Max",
		Melee: meleeNever, Rebalanced: true,
		Ratio: func(in FormulaInput) float64 {
			size := 1.3
			switch {
			case in.MonIs("size", "small"):
				size = 1.5
			case in.MonIs("size", "large"):
				size = 1.2
			}
			tactics := float64(in.LearnName("Self Study Tactics"))
			return genRebalance_hyper(in, (700+lv(in)*(800+tactics*3))*size+in.T(POW)*3, false, 2, 1, 5)
		}})
	// Its cooldown: 0,35 s (LATAM 0,3 s).
	regPhaseTiming(PhaseKRO2212, "HN_SPIRAL_PIERCE_MAX", PhaseTiming{Cooldown: &TimeSpec{Base: 0.35}})
}
