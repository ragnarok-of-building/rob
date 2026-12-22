package clientimport

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"ragnarok-of-building/internal/script"
)

func evalDesc(t *testing.T, desc []string, names map[string][]int, refine, baseLv int) (script.Result, []DescCombo, int) {
	t.Helper()
	s, combos, skipped := DescScript(1, desc, names, map[string]string{"vulcão de flechas": "CG_ARROWVULCAN"})
	return script.Eval(s, script.Context{Refine: refine, BaseLv: baseLv}), combos, skipped
}

func TestDescRefineSteps(t *testing.T) {
	desc := strings.Split(`Capa feita de couro e plantas encontradas em uma Gruta desconhecida de Mjolnir.
--------------------------
A cada 2 refinos:
ATQ +10.
Dano físico +2%.
A cada 4 refinos:
Dano físico contra todos os tamanhos +5%.
--------------------------
Refino +7 ou mais:
Precisão perfeita +30.
Refino +9 ou mais:
Ignora 20% da DEF e DEFM das raças Amorfo e Humanoide.
--------------------------
Conjunto
[Bota Desconhecida FOR]
ATQ +50. POD +7.
Bota com refino +10 ou mais:
Conjuração fixa -0,5 segundos.
--------------------------
Tipo: Capa
DEF: 40 DEFM: 0
Peso: 50`, "\n")
	names := map[string][]int{"bota desconhecida for": {2}}
	r, combos, _ := evalDesc(t, desc, names, 9, 200)
	if r.Bonus["bBaseAtk"] != 40 || r.Bonus["bAtkRate"] != 8 || r.Extra["bAddSize Size_All"] != 10 {
		t.Errorf("refine steps at +9: %v %v", r.Bonus, r.Extra)
	}
	if r.Bonus["bPerfectHitAddRate"] != 30 || r.Extra["bIgnoreDefRaceRate RC_Formless"] != 20 || r.Extra["bIgnoreMdefRaceRate RC_DemiHuman"] != 20 {
		t.Errorf("refine thresholds at +9: %v %v", r.Bonus, r.Extra)
	}
	r, _, _ = evalDesc(t, desc, names, 6, 200)
	if r.Bonus["bPerfectHitAddRate"] != 0 || r.Bonus["bBaseAtk"] != 30 {
		t.Errorf("+6: %v", r.Bonus)
	}
	if len(combos) != 1 || combos[0].Items[1] != 2 {
		t.Fatalf("combos %+v", combos)
	}
	cr := script.Eval(combos[0].Script, script.Context{})
	if cr.Bonus["bBaseAtk"] != 50 || cr.Bonus["bPow"] != 7 || cr.Bonus["bFixedCast"] != 0 {
		t.Errorf("combo: %v (the boot-refine line must be skipped)", cr.Bonus)
	}
}

func TestDescBaseLevelAndEvent(t *testing.T) {
	desc := strings.Split(`A cada 10 níveis de base até o 200:
ATQ +10. DEF +3. DEFM +1.
--------------------------
[Durante o Evento]
Taxa de DROP +7%.
Dano físico e mágico contra todas as raças de monstro +10%.
--------------------------
Tipo: Carta`, "\n")
	r, _, _ := evalDesc(t, desc, nil, 0, 250)
	if r.Bonus["bBaseAtk"] != 200 || r.Bonus["bDef"] != 60 || r.Bonus["bMdef"] != 20 {
		t.Errorf("base level 250 capped at 200: %v", r.Bonus)
	}
	if len(r.Extra) != 0 {
		t.Errorf("event bonuses must not count: %v", r.Extra)
	}
}

func TestDescPlainLinesAndAlternatives(t *testing.T) {
	desc := strings.Split(`CRÍT +5.
Precisão perfeita +10.
Velocidade de ataque +1.
Dano físico à distância +5%.
Dano físico corpo a corpo +5%.
Dano de [Vulcão de Flechas] +15%.
--------------------------
Conjunto
Anel do Lobo Cinzento ou
Pingente do Lobo Cinzento
Pós-conjuração -5%.
2% de chance de converter 2% do dano físico causado em HP e SP.`, "\n")
	names := map[string][]int{"anel do lobo cinzento": {10}, "pingente do lobo cinzento": {11}}
	r, combos, skipped := evalDesc(t, desc, names, 0, 200)
	if r.Bonus["bCritical"] != 5 || r.Bonus["bAspd"] != 1 || r.Bonus["bLongAtkRate"] != 5 || r.Bonus["bShortAtkRate"] != 5 {
		t.Errorf("plain: %v", r.Bonus)
	}
	if r.Extra[`bSkillAtk "CG_ARROWVULCAN"`] != 15 && r.Extra["bSkillAtk CG_ARROWVULCAN"] != 15 {
		t.Errorf("skill bonus: %v", r.Extra)
	}
	if len(combos) != 2 || combos[0].Items[1] != 10 || combos[1].Items[1] != 11 {
		t.Fatalf("alternatives: %+v", combos)
	}
	if cr := script.Eval(combos[0].Script, script.Context{}); cr.Bonus["bDelayrate"] != -5 {
		t.Errorf("combo: %v", cr.Bonus)
	}
	if skipped != 1 {
		t.Errorf("skipped %d, want 1 (the proc line)", skipped)
	}
}

// TestDescSetWeaponLines: a set written without brackets, opened by a proc
// line, with lines on the weapon's refine and grade (Colar Consagrado:
// Destino with Manual Vivatus Fides).
func TestDescSetWeaponLines(t *testing.T) {
	desc := []string{
		"Conjuração variável -10%.", "--------------------------",
		"Conjunto", "Manual Vivatus Fides",
		"3% de chance de converter 7% do dano físico causado em HP.",
		"Arma com refino +10 ou mais:", "Custo de SP das habilidades -10%.", "Dano de [Chute Meia-Lua] +10%.",
		"Arma Grau C ou mais:", "POD e P.ATQ +5.", "Dano de [Chute Meia-Lua] +10% adicional.",
		"--------------------------", "Conjunto", "Compêndio Desconhecido", "Dano físico +5%.",
	}
	names := map[string][]int{"manual vivatus fides": {540046}}
	skills := map[string]string{"chute meia-lua": "SKE_MIDNIGHT_KICK"}
	_, combos, _ := DescScript(491119, desc, names, skills)
	if len(combos) != 1 {
		t.Fatalf("combos %+v, want the one with Manual Vivatus Fides", combos)
	}
	want := "if (getequiprefinerycnt(EQI_HAND_R) >= 10) { bonus bUseSPrate,-10; }\n" +
		"if (getequiprefinerycnt(EQI_HAND_R) >= 10) { bonus2 bSkillAtk,\"SKE_MIDNIGHT_KICK\",10; }\n" +
		"if (getenchantgrade(EQI_HAND_R) >= ENCHANTGRADE_C) { bonus bPow,5; bonus bPAtk,5; }\n" +
		"if (getenchantgrade(EQI_HAND_R) >= ENCHANTGRADE_C) { bonus2 bSkillAtk,\"SKE_MIDNIGHT_KICK\",10; }\n"
	if cb := combos[0]; !slices.Equal(cb.Items, []int{491119, 540046}) || cb.Script != want {
		t.Errorf("combo %v:\n%s\nwant:\n%s", cb.Items, cb.Script, want)
	}
}

// TestEventScript: Batata Quente's event block, without its sets.
func TestEventScript(t *testing.T) {
	got := EventScript([]string{"Uma batata.", "-------", "[Durante o Evento]", "EXP obtida por monstros +5%.",
		"Dano físico corpo a corpo +10%.", "Ao derrotar monstros:", "3% de chance de derrubar algo.", "-", "Conjunto", "Dano físico +10%."}, nil)
	if got != "bonus bShortAtkRate,10;\n" {
		t.Errorf("event script %q", got)
	}
}

// TestDescAutocastAndSkillPairs: the Cajado Vivatus Fides set of Colar
// Consagrado: Destino, whose lines name two skills at once and cast one
// skill on using another; and a chance autocast with two triggers.
func TestDescAutocastAndSkillPairs(t *testing.T) {
	desc := []string{
		"--------------------------", "Conjunto", "Cajado Vivatus Fides", "Dano mágico +10%.",
		"Arma com refino +10 ou mais:",
		"Ao usar [Talismã da Fênix] autoconjura [Talismã do Jabuti] nv.4.",
		"Dano de [Talismã da Fênix] e [Talismã do Jabuti] +10%.",
		"Arma Grau C ou mais:", "Dano de [Talismã da Fênix] e [Talismã do Jabuti] +10% adicional.",
		"--------------------------", "Conjunto", "Cajado Vivatus Fides",
		"3% de chance de converter 7% do dano físico causado em HP.", "Arma com refino +10 ou mais:",
		"Ao usar [Talismã da Fênix], 50% de chance de autoconjurar [Talismã do Jabuti] nv.8.",
		"--------------------------",
		"Ao usar [Mammonita] ou [Choque do Carrinho] 20% de chance de autoconjurar [Ferimento Mortal] nv.2.",
		"Ao usar [Nevasca], 20% chance de autoconjurar [Escudo Mágico] nv.10 em si.",
	}
	names := map[string][]int{"cajado vivatus fides": {550064}}
	skills := map[string]string{"talismã da fênix": "SOA_TALISMAN_OF_RED_PHOENIX", "talismã do jabuti": "SOA_TALISMAN_OF_BLACK_TORTOISE",
		"mammonita": "MC_MAMMONITE", "choque do carrinho": "WS_CARTTERMINATION", "ferimento mortal": "NPC_CRITICALWOUND",
		"nevasca": "WZ_STORMGUST", "escudo mágico": "MG_SAFETYWALL"}
	s, combos, _ := DescScript(491119, desc, names, skills)
	r := script.Eval(s, script.Context{})
	want := map[string]int{"bAutoSpellOnSkill MC_MAMMONITE NPC_CRITICALWOUND 2": 200, "bAutoSpellOnSkill WS_CARTTERMINATION NPC_CRITICALWOUND 2": 200}
	if !maps.Equal(r.Extra, want) {
		t.Errorf("item: %v, want %v (no cast on the user)", r.Extra, want)
	}
	if len(combos) != 2 {
		t.Fatalf("combos %+v", combos)
	}
	// After a proc line, an autocast with a chance is still read.
	if cr := script.Eval(combos[1].Script, script.Context{SlotRefine: map[string]int{"EQI_HAND_R": 10}}); cr.Extra["bAutoSpellOnSkill SOA_TALISMAN_OF_RED_PHOENIX SOA_TALISMAN_OF_BLACK_TORTOISE 8"] != 500 {
		t.Errorf("set after a proc line: %v\n%s", cr.Extra, combos[1].Script)
	}
	cr := script.Eval(combos[0].Script, script.Context{SlotRefine: map[string]int{"EQI_HAND_R": 12}, SlotGrade: map[string]int{"EQI_HAND_R": 2}})
	want = map[string]int{
		"bAutoSpellOnSkill SOA_TALISMAN_OF_RED_PHOENIX SOA_TALISMAN_OF_BLACK_TORTOISE 4": 1000,
		"bSkillAtk SOA_TALISMAN_OF_RED_PHOENIX":                                          20, "bSkillAtk SOA_TALISMAN_OF_BLACK_TORTOISE": 20,
	}
	if !maps.Equal(cr.Extra, want) {
		t.Errorf("set: %v\nwant %v\n%s", cr.Extra, want, combos[0].Script)
	}
}

// TestSnowmanEvent: [Visual] Homem de Neve's event bonus, whose wording
// EventScript does not read: at base level 227, HP +250 × 11, physical
// damage against every race and MATK +2% × 7.
func TestSnowmanEvent(t *testing.T) {
	r := script.Eval(eventScripts[400232], script.Context{BaseLv: 227})
	if r.Bonus["bMaxHP"] != 2750 || r.Bonus["bMatkRate"] != 14 || r.Extra["bAddRace RC_All"] != 14 {
		t.Errorf("bonus %v extra %v", r.Bonus, r.Extra)
	}
}

// TestDescGradesAndSets: Casaco de Wolfchev (client of 2026-12-21): grades,
// "HP e SP máx.", a refine step inside a grade, and sets with no "Conjunto".
func TestDescGradesAndSets(t *testing.T) {
	desc := strings.Split(`Todos os atributos +5.
A cada refino:
C.MAIS +1.
Refino +11 ou mais:
Dano físico e mágico +7%.
Recarga de [Vulcão de Flechas] -9 segundos.
--------------------------
Grau D ou mais:
Todos os talentos +5.
Grau C ou mais:
HP e SP máx. +10%.
Grau A ou mais:
A cada 3 refinos:
P.ATQ +2.
--------------------------
Efeito:
INT +70.
Nível de base 200 ou mais:
DEF +7.
--------------------------
[Carta A] ou
[Carta B]
SP máx. +2.000.
Resistência à propriedade Neutro +20%.
A cada 10 de FOR base:
POD +1.
--------------------------
Tipo: Capa`, "\n")
	s, combos, skipped := DescScript(1, desc, map[string][]int{"carta a": {2}, "carta b": {3}}, map[string]string{"vulcão de flechas": "CG_ARROWVULCAN"})
	at := func(refine, grade, lv int) script.Result {
		return script.Eval(s, script.Context{Refine: refine, Grade: grade, BaseLv: lv})
	}
	r := at(11, 0, 199)
	if r.Bonus["bAllTraitStats"] != 0 || r.Bonus["bMaxHPrate"] != 0 || r.Bonus["bPAtk"] != 0 || r.Bonus["bInt"] != 0 || r.Bonus["bDef"] != 0 {
		t.Errorf("no grade, proc or level: %v", r.Bonus)
	}
	if r.Bonus["bHPlus"] != 11 || r.Bonus["bAtkRate"] != 7 || r.Bonus["bMatkRate"] != 7 || r.Extra["bSkillCooldown CG_ARROWVULCAN"] != -9000 {
		t.Errorf("+11: %v %v", r.Bonus, r.Extra)
	}
	r = at(11, 2, 200)
	if r.Bonus["bAllTraitStats"] != 5 || r.Bonus["bMaxHPrate"] != 10 || r.Bonus["bMaxSPrate"] != 10 || r.Bonus["bPAtk"] != 0 || r.Bonus["bDef"] != 7 {
		t.Errorf("grade C: %v", r.Bonus)
	}
	if r = at(11, 4, 200); r.Bonus["bPAtk"] != 6 {
		t.Errorf("grade A: %v", r.Bonus)
	}
	if skipped != 1 { // the proc's INT
		t.Errorf("skipped %d", skipped)
	}
	if len(combos) != 2 || combos[0].Items[1] != 2 || combos[1].Items[1] != 3 {
		t.Fatalf("sets %+v", combos)
	}
	r = script.Eval(combos[0].Script, script.Context{Param: map[string]int{"bStr": 125}})
	if r.Bonus["bMaxSP"] != 2000 || r.Extra["bSubEle Ele_Neutral"] != 20 || r.Bonus["bPow"] != 12 {
		t.Errorf("set: %v %v", r.Bonus, r.Extra)
	}
}

// TestDescSteps: steps by skill level and by base level in brackets; a step
// of a set the reader does not know leaves the item's own lines read whole.
func TestDescSteps(t *testing.T) {
	desc := strings.Split(`A cada 2 níveis de [Lições de Música] ou [Lições de Dança]:
ATQ +2.
A cada 40 níveis de base (até o 120):
ATQM +10.
--------------------------
Conjunto
[Espada Primordial]
A cada 12 de FOR ou SOR base:
Dano físico +1%.`, "\n")
	s, combos, skipped := DescScript(1, desc, map[string][]int{"espada primordial": {2}},
		map[string]string{"lições de música": "BA_MUSICALLESSON", "lições de dança": "DC_DANCINGLESSON"})
	r := script.Eval(s, script.Context{BaseLv: 250, Skills: map[string]int{"DC_DANCINGLESSON": 9}})
	if r.Bonus["bBaseAtk"] != 8 || r.Bonus["bMatk"] != 30 || r.Skipped != 0 {
		t.Errorf("steps: %v\n%s", r, s)
	}
	if skipped != 0 || len(combos) != 0 {
		t.Errorf("skipped %d, sets %+v", skipped, combos)
	}
}
