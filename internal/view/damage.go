package view

import (
	"maps"
	"sort"
	"strconv"
	"strings"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// damageView is the Alvo / Dano window.
type damageView struct {
	Target     *gamedata.Monster
	TargetInfo []bonusLine
	// TargetTags: the target's race, element and size (and Chefe/MVP), for
	// the Resumo, under its name.
	TargetTags  string
	Dmg         calc.DamageResult
	Skills      []atkSkill
	Levels      []int
	Elements    [][2]string // value, label
	Atk         calc.AttackChoice
	Ratio       int
	RatioSource string // "fórmula LATAM", "descrição", "manual", "ataque básico", "não encontrado"
	// RatioPhase: the formula is the build's phase's, not LATAM's.
	RatioPhase  bool
	Hits        int
	ElementName string
	Variants    []string // labels when the skill has several damage lines
	Variant     int
	StackMax    int // > 0 when the skill uses stacks
	Stack       int
	// Parts: the kinds of hit a use is made of, with how many count.
	Parts []calc.PartHits
	// Table: every learned damaging skill against the target (build view
	// only; the optimizer leaves it empty).
	Table []skillRow
	// Timing: how often the attack goes, for the damage per second.
	Timing calc.Timing
	// Converters: every element against the target, when the attack takes
	// the weapon's element (empty when the skill has its own element or
	// there is no target).
	Converters []Converter
	// Autocasts: the skills cast by themselves on using this one (gear, pet,
	// class), already in Dmg.Expected at their chance.
	Autocasts []Autocast
	// The target and attack Dmg was computed with, for the build view's
	// converters (the optimizer does not need them).
	mon *gamedata.Monster
	atk calc.Attack
}

// Converter is one attack element against the target: the element table's
// % on it, and whether it does the most damage put on as the LATAM
// elemental converters put it (EFST_ATTACK_PROPERTY_*: the status ATK
// stays neutral, see calc.AttackPropertyOn).
type Converter struct {
	Element  string // calc element ("Fire"...)
	Label    string
	Pct      int  // the element table's % on the target (weapon ATK)
	Best     bool // the most expected damage (none when no element gains)
	Selected bool // the attack's element now (forced or the weapon's)
	Forced   bool // put on the attack (a click on it goes back to the weapon's)
}

// converterElements are the attack elements, in the element table's order.
var converterElements = []string{"Neutral", "Water", "Earth", "Fire", "Wind", "Poison", "Holy", "Dark", "Ghost", "Undead"}

// converters lists every attack element against m, the one with the most
// expected damage marked Best when it beats the weapon's element.
func converters(b calc.Build, r calc.Result, c *gamedata.Catalog, m *gamedata.Monster, atk calc.Attack, l string) []Converter {
	weapon := atk
	weapon.Element = ""
	wd := calc.Damage(b, r, c, m, weapon)
	cur := wd.Element
	if atk.Element != "" {
		cur = calc.Damage(b, r, c, m, atk).Element
	}
	var out []Converter
	same, best, bestExp := true, -1, wd.Expected*1.0005
	for _, e := range converterElements {
		// As a converter puts it (the status ATK stays neutral).
		bb := b
		bb.Atk.States = maps.Clone(b.Atk.States)
		calc.SetAttackProperty(&bb, e)
		x := atk
		x.Element = e
		d := calc.Damage(bb, r, c, m, x)
		if d.Expected != wd.Expected {
			same = false
		}
		if d.Expected > bestExp {
			best, bestExp = len(out), d.Expected
		}
		out = append(out, Converter{Element: e, Label: tr(l, elementPT[e]), Pct: d.EleAtkPct,
			Selected: cur == e, Forced: atk.Element == e})
	}
	if same { // the skill's own element: no element changes anything
		return nil
	}
	if best >= 0 {
		out[best].Best = true
	}
	return out
}

type atkSkill struct {
	ID       int
	Name     string
	Selected bool
}

var elementPT = map[string]string{"Neutral": "Neutro", "Water": "Água", "Earth": "Terra", "Fire": "Fogo", "Wind": "Vento",
	"Poison": "Veneno", "Holy": "Sagrado", "Dark": "Sombrio", "Ghost": "Fantasma", "Undead": "Maldito"}
var sizePT = map[string]string{"Small": "Pequeno", "Medium": "Médio", "Large": "Grande"}

func racePT(r string) string {
	for k, v := range raceNames {
		if strings.EqualFold(k, "RC_"+r) {
			return v
		}
	}
	return r
}

func (s *Server) damageView(b calc.Build, r calc.Result, l string) damageView {
	c := s.opt.Catalog
	v := damageView{Atk: b.Atk, Hits: max(1, b.Atk.Hits)}
	v.Elements = append(v.Elements, [2]string{"", "Da arma"})
	for _, e := range calc.Elements {
		v.Elements = append(v.Elements, [2]string{e, elementPT[e]})
	}
	for id, lv := range b.Skills {
		// Passives are never cast: only the active skills are offered.
		if sk := c.Skills[id]; sk != nil && lv > 0 && !sk.Free() && (!sk.Passive || id == b.Atk.Skill) {
			v.Skills = append(v.Skills, atkSkill{ID: id, Name: sk.Name.Get(l), Selected: id == b.Atk.Skill})
		}
	}
	sort.Slice(v.Skills, func(i, j int) bool { return v.Skills[i].Name < v.Skills[j].Name })
	if b.Atk.Skill != 0 {
		for i := 1; i <= b.Skills[b.Atk.Skill]; i++ {
			v.Levels = append(v.Levels, i)
		}
	}

	// Skill ratio: manual value wins, then the LATAM formula, then the
	// description's per-level %, then 100%.
	m := c.Monster(b.Target)
	sk := c.Skills[b.Atk.Skill]
	var formula *calc.SkillFormula
	if sk != nil {
		formula = calc.FormulaFor(c, b.Phase, b.Job, sk.Code)
		if vs := formula.Variants(); len(vs) > 1 {
			for _, f := range vs {
				v.Variants = append(v.Variants, f.Variant)
			}
			v.Variant = min(max(b.Atk.Variant, 0), len(vs)-1)
			formula = formula.Pick(v.Variant)
		}
	}
	in := calc.FormulaInput{
		Lv: b.Atk.Level, BaseLv: b.BaseLv, Stats: r.FinalStats(), Traits: r.FinalTraits(),
		Learned: b.Skills, Catalog: c, Monster: m, Weapon: r.WeaponType, WeaponLv: r.WeaponLv,
		WeaponWt: r.WeaponWeight, MaxHP: r.HP, MaxSP: r.SP, States: b.Atk.States, Stack: b.Atk.Stack, Landed: b.Landed[b.Atk.Skill],
		JobLv: b.JobLv, HIT: r.HIT, FLEE: r.FLEE, CRIT: r.CRIT, ASPD: r.ASPD,
		WeaponRefine: r.WeaponRefine, WeaponATK: r.WeaponATK,
		ShieldWt: r.ShieldWeight, ShieldRefine: r.ShieldRefine,
	}
	atk := calc.Attack{Hits: b.Atk.Hits, Element: b.Atk.Element}
	if sk != nil {
		atk.SkillCode = sk.Code
	}
	switch {
	case b.Atk.Skill == 0 && b.Atk.Ratio == 0:
		v.Ratio, v.RatioSource = 100, "ataque básico"
	case b.Atk.Ratio > 0:
		v.Ratio, v.RatioSource = b.Atk.Ratio, "manual"
	case formula != nil:
		atk.Formula, atk.Input = formula, in
		v.Ratio, v.RatioSource = int(formula.Ratio(in)), "fórmula LATAM"
		v.RatioPhase = formula.Phase != ""
		if formula.Source != "" {
			v.RatioSource = "fórmula " + formula.Source
		}
		if formula.Hits != nil {
			v.Hits = max(1, formula.Hits(in))
		}
		v.Parts = formula.PartHits(in)
		if formula.Stack[1] > 0 {
			v.StackMax, v.Stack = formula.Stack[1], max(formula.Stack[0], b.Atk.Stack)
		}
	default:
		if pct, ok := sk.RatioAt(b.Atk.Level); ok {
			v.Ratio, v.RatioSource = pct, "descrição"
		} else {
			v.Ratio, v.RatioSource = 100, "não encontrado"
		}
	}
	if atk.Formula == nil {
		atk.SkillRatio = float64(v.Ratio)
	}

	// The pace needs no target: the Resumo shows the skill's cast either way.
	v.Timing = calc.AttackTiming(r, c, b.Atk.Skill, b.Atk.Level)
	if m == nil {
		return v
	}
	v.Target = m
	cls := "Normal"
	if m.Class == "Boss" {
		cls = "Chefe"
	}
	if m.MVP {
		cls = "MVP"
	}
	v.TargetInfo = []bonusLine{
		{"Nível", itoa(m.Level)}, {"HP", fmtInt(int64(m.HP))},
		{"Raça", tr(l, racePT(m.Race))}, {"Elemento", tr(l, elementPT[m.Element]) + " " + itoa(m.ElementLv)},
		{"Tamanho", tr(l, sizePT[m.Size])}, {"Classe", tr(l, cls)},
		{"DEF", itoa(m.DEF) + " + " + itoa(m.SoftDEF())}, {"DEFM", itoa(m.MDEF) + " + " + itoa(m.SoftMDEF())},
	}
	v.TargetTags = tr(l, racePT(m.Race)) + " · " + tr(l, elementPT[m.Element]) + " " + itoa(m.ElementLv) + " · " + tr(l, sizePT[m.Size])
	if cls != "Normal" {
		v.TargetTags += " · " + tr(l, cls)
	}
	if m.RES > 0 || m.MRES > 0 {
		v.TargetInfo = append(v.TargetInfo, bonusLine{"RES / MRES", itoa(m.RES) + " / " + itoa(m.MRES)})
	}
	if m.DamageTaken != 100 {
		v.TargetInfo = append(v.TargetInfo, bonusLine{"Dano recebido", itoa(m.DamageTaken) + "%"})
	}
	v.Dmg = calc.Damage(b, r, c, m, atk)
	// What the attack casts by itself counts in the damage per use.
	on := tr(l, "Ataque básico")
	if sk != nil {
		on = sk.Name.Get(l)
	}
	v.addAutocasts(autocasts(b, r, c, m, atk.SkillCode, formula != nil && formula.Magic, v.Timing.PerSec, in, l), on)
	v.mon, v.atk = m, atk
	v.ElementName = tr(l, elementPT[v.Dmg.Element])
	return v
}

func itoa(n int) string { return fmtInt(int64(n)) }

// fmtInt formats with dots as thousands separators (PT style).
func fmtInt(n int64) string {
	s := strings.TrimPrefix(strconv.FormatInt(n, 10), "-")
	var b strings.Builder
	if n < 0 {
		b.WriteByte('-')
	}
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	return b.String()
}
