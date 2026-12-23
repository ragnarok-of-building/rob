package calc

import "strconv"

// squareInside is Fenda do Abismo's variant with the caster in its area.
const squareInside = 1

// What the skills cast by themselves need (autocast.go). This file's init
// runs after latam_gen.go's (file name order).

func init() {
	// Skills latam-ro-calc writes at their top level only: the hits by level
	// (the client's tables; an autocast is often below the top).
	byLevel := func(plus int, codes ...string) {
		for _, fs := range latamByJob {
			for _, code := range codes {
				if f := fs[code]; f != nil {
					f.Hits = func(in FormulaInput) int { return in.Lv + plus }
				}
			}
		}
	}
	byLevel(0, "MG_FIREBOLT", "MG_COLDBOLT", "MG_LIGHTNINGBOLT")
	byLevel(2, "SO_PSYCHIC_WAVE")
	// Zero Absoluto hits once per level (rAthena; at level 3, a recording of
	// 2026-12-15 has three times the damage of one hit).
	byLevel(0, "WL_FROSTMISTY")

	// Fenda do Abismo hits twice every 0.3 s with the caster standing in it
	// (rAthena; all 602 hits of the Mandraque replay of 23/12/2026).
	if out := latamByJob["JT_ABYSS_CHASER"]["ABC_ABYSS_SQUARE"]; out != nil {
		in := *out
		out.Variant, in.Variant = "Fora da área", "Dentro da área"
		in.Hits = func(FormulaInput) int { return 20 }
		regJob("JT_ABYSS_CHASER", &in)
	}

	// Invocação do Abismo is on by itself at the level learned: it lasts
	// longer than its cooldown and only adds casts to the basic attack.
	abyss := ClassBuff{Name: "From the Abyss", Skill: "ABC_FROM_THE_ABYSS", Label: "Invocação do Abismo", AutoSkill: 5317, Choices: levelChoices(5)}
	abyss.Choices[0] = [2]string{strconv.Itoa(autoOff), "—"}
	regClassBuffs("JT_ABYSS_CHASER", []ClassBuff{abyss})
	// Desejo das Sombras: MATK +5 per level while on (the client's ATQM
	// column; rAthena status_calc_matk), besides the spell it casts.
	for _, job := range []string{"JT_SHADOW_CHASER", "JT_SHADOW_CHASER_H"} {
		regClassBuffs(job, []ClassBuff{{Name: "Auto Shadow Spell", Skill: "SC_AUTOSHADOWSPELL", Label: "Desejo das Sombras", Choices: levelChoices(10),
			Scripts: perLevelScript(10, func(lv int) string { return "bonus bMatk," + strconv.Itoa(5*lv) + ";" })}})
	}
}
