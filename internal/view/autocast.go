package view

import (
	"math"
	"sort"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// Autocast is a skill cast by itself on the attack (calc.Autocasts): its
// damage on the target, counted in the expected damage per use at its
// chance.
type Autocast struct {
	On       string // the attack used
	Name     string // the skill cast
	Lv       int
	Rate     float64 // casts per use, 0-1
	Expected float64 // expected damage of one cast
	// Limited: Rate is below the skill's chance, because the attack is
	// faster than what the casts spend comes back (the abyss orbs).
	Limited bool
}

// autocasts lists the damaging skills the build casts by itself on using the
// skill on ("" = the basic attack, perSec times a second), with their damage
// against m. Skills without a damage formula (Lex Aeterna, Ferimento
// Mortal...) are left out.
func autocasts(b calc.Build, r calc.Result, c *gamedata.Catalog, m *gamedata.Monster, on string, magic bool, perSec float64, in calc.FormulaInput, l string) []Autocast {
	if m == nil {
		return nil
	}
	var out []Autocast
	picked := map[string]int{} // calc.Autocast.Pick -> its place in out
	for _, k := range calc.Autocasts(b, r, c, on, magic) {
		sk, f := calc.SkillByCode(c, k.Skill), calc.CastFormula(c, b.Phase, b.Job, k.Skill)
		if sk == nil || f == nil {
			continue
		}
		if vs := f.Variants(); len(vs) > 1 {
			f = f.Pick(k.Variant)
		}
		x := in
		x.Lv, x.Stack, x.Landed = k.Lv, 0, nil
		d := calc.Damage(b, r, c, m, calc.Attack{SkillCode: k.Skill, Formula: f, Input: x, Element: b.Atk.Element})
		if d.Expected <= 0 {
			continue
		}
		a := Autocast{Name: sk.Name.Get(l), Lv: k.Lv, Rate: k.Rate, Expected: d.Expected}
		if k.MaxPerSec > 0 && perSec > 0 && k.MaxPerSec/perSec < a.Rate {
			a.Rate, a.Limited = k.MaxPerSec/perSec, true
		}
		if k.Pick != "" {
			if i, ok := picked[k.Pick]; ok {
				if a.Rate*a.Expected > out[i].Rate*out[i].Expected {
					out[i] = a
				}
				continue
			}
			picked[k.Pick] = len(out)
		}
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Rate*out[i].Expected > out[j].Rate*out[j].Expected })
	return out
}

// addAutocasts counts what the attack casts by itself in its damage per use
// and in the uses to kill.
func (v *damageView) addAutocasts(as []Autocast, on string) {
	v.Autocasts = as
	for i, ac := range as {
		as[i].On = on
		v.Dmg.Expected += ac.Rate * ac.Expected
	}
	if len(as) > 0 && v.Dmg.Expected > 0 && v.Target.HP > 0 {
		v.Dmg.HitsToKill = int(math.Ceil(float64(v.Target.HP) / v.Dmg.Expected))
	}
}
