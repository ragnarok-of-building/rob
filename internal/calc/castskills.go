package calc

// castOnly are the skills an item casts that no class has a formula for
// here (old skills nobody attacks with, monster skills): without them their
// casts would silently do no damage. The ratios are latam-ro-calc's
// item-auto-cast-skills.ts and shared-skills.ts (MIT), from the client's
// tables; the monster skills are rAthena's. CastFormula reads them last.
var castOnly = map[string]*SkillFormula{}

func init() {
	linear := func(base, perLv float64) func(FormulaInput) float64 {
		return func(in FormulaInput) float64 { return base + perLv*float64(in.Lv) }
	}
	add := func(code, name string, f SkillFormula) {
		f.Code, f.Name, f.CritRate, f.CritDmg = code, name, 1, 1
		castOnly[code] = &f
	}
	// Magic.
	add("MG_SOULSTRIKE", "Soul Strike", SkillFormula{Magic: true, Element: "Ghost", Hits: func(in FormulaInput) int { return (in.Lv + 1) / 2 },
		Ratio: func(in FormulaInput) float64 { // +5% per level on the undead (client; rAthena)
			if m := in.Monster; m != nil && (m.Race == "Undead" || m.Element == "Undead") {
				return 100 + 5*float64(in.Lv)
			}
			return 100
		}})
	add("MG_NAPALMBEAT", "Napalm Beat", SkillFormula{Magic: true, Element: "Ghost", Ratio: linear(70, 10)})
	add("MG_FIREBALL", "Fire Ball", SkillFormula{Magic: true, Element: "Fire", Ratio: linear(140, 20)})
	add("MG_FROSTDIVER", "Frost Diver", SkillFormula{Magic: true, Element: "Water", Ratio: linear(100, 10)})
	add("MG_THUNDERSTORM", "Thunderstorm", SkillFormula{Magic: true, Element: "Wind", Ratio: linear(100, 0), Hits: func(in FormulaInput) int { return in.Lv }})
	add("PR_TURNUNDEAD", "Turn Undead", SkillFormula{Magic: true, Element: "Holy", Ratio: linear(30, 0), Partial: "a chance de matar na hora não entra"})
	// Physical.
	melee := func(code, name string, f SkillFormula) {
		f.Melee = meleeAlways
		add(code, name, f)
	}
	melee("SM_BASH", "Bash", SkillFormula{Ratio: linear(100, 30)})
	melee("SM_MAGNUM", "Magnum Break", SkillFormula{Element: "Fire", Ratio: linear(100, 20)})
	melee("TF_POISON", "Envenom", SkillFormula{Element: "Poison", Ratio: linear(100, 0), Flat: func(in FormulaInput) int64 { return 15 * int64(in.Lv) }})
	melee("KN_PIERCE", "Pierce", SkillFormula{Ratio: linear(100, 10), Hits: func(in FormulaInput) int {
		if in.Monster != nil {
			switch in.Monster.Size {
			case "Medium":
				return 2
			case "Large":
				return 3
			}
		}
		return 1
	}})
	melee("AS_SONICBLOW", "Sonic Blow", SkillFormula{Ratio: linear(200, 100)})
	melee("RG_INTIMIDATE", "Intimidate", SkillFormula{Ratio: linear(100, 30)})
	melee("MO_INVESTIGATE", "Occult Impaction", SkillFormula{Ratio: linear(0, 100), IgnoreDef: true, Hit100: true})
	melee("GC_DARKCROW", "Dark Claw", SkillFormula{Ratio: linear(0, 100)})
	melee("NC_MAGMA_ERUPTION", "Lava Flow", SkillFormula{Ratio: linear(450, 50), Partial: "só o impacto; o dano fixo da área não entra"})
	melee("SJ_FLASHKICK", "Flash Kick", SkillFormula{Ratio: linear(100, 0)})
	melee("CR_GRANDCROSS", "Grand Cross", SkillFormula{Element: "Holy", Ratio: linear(50, 20), Hits: func(FormulaInput) int { return 3 }, Partial: "só a metade física (ATQ); a mágica não entra"})
	melee("RK_STORMBLAST", "Storm Blast", SkillFormula{CanCrit: func(FormulaInput) bool { return true },
		Ratio: func(in FormulaInput) float64 { // the Rune Mastery learned is 0 on the other classes
			return in.S(STR) / 8 * 140 * float64(in.BaseLv) / 100
		}, Partial: "sem a Perícia em Runas"})
	castOnly["RK_STORMBLAST"].CritDmg = 0.5
	melee("NPC_PULSESTRIKE", "Pulse Strike", SkillFormula{Ratio: linear(0, 100)})
	melee("NPC_HELLJUDGEMENT", "Hell's Judgement", SkillFormula{Ratio: linear(0, 100)})
	// Terremoto: weapon ATK in three waves, past the DEF.
	melee("NPC_EARTHQUAKE", "Earthquake", SkillFormula{IgnoreDef: true, IgnoreSoftDef: true, Hits: func(FormulaInput) int { return 3 },
		Ratio: func(in FormulaInput) float64 {
			r := 200 + 100*float64(in.Lv) + 100*float64(in.Lv/2)
			if in.Lv > 4 {
				r += 100
			}
			return r
		}})
}
