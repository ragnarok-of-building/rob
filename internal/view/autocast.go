package view

import (
	"sort"
	"strconv"
	"strings"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// Autocast is a skill the gear casts on using the attack's skill
// (bAutoSpellOnSkill): its damage on the target, counted in the expected
// damage per use at its chance.
type Autocast struct {
	On       string // the skill used
	Name     string // the skill cast
	Lv       int
	Rate     float64 // 0-1
	Expected float64 // expected damage of one cast
}

// autocasts lists the damaging skills the build casts on using skill, with
// their damage against m: rAthena's
//
//	bonus4 bAutoSpellOnSkill,"on","cast",lv,rate;      (rate in 1/10 %)
//	bonus5 bAutoSpellOnSkill,"on","cast",lv,rate,flag; (flag&1: on the user)
//
// Casts on the user (Escudo Mágico...) and skills without a damage formula
// (Lex Aeterna, Ferimento Mortal...) are left out.
func autocasts(b calc.Build, r calc.Result, c *gamedata.Catalog, m *gamedata.Monster, on string, in calc.FormulaInput, l string) []Autocast {
	if on == "" || m == nil {
		return nil
	}
	type key struct {
		code string
		lv   int
	}
	rates := map[key]int{}
	for k, v := range r.Extra {
		f := strings.Fields(k)
		if len(f) < 4 || f[0] != "bAutoSpellOnSkill" || !strings.EqualFold(strings.Trim(f[1], `"`), on) {
			continue
		}
		lv, err := strconv.Atoi(f[3])
		if err != nil || lv <= 0 {
			continue
		}
		rate := v
		if len(f) == 5 { // bonus5: the value is the flag
			if v&1 != 0 {
				continue
			}
			if rate, err = strconv.Atoi(f[4]); err != nil {
				continue
			}
		}
		if rate > 0 {
			rates[key{strings.Trim(f[2], `"`), lv}] += rate
		}
	}
	var out []Autocast
	for k, rate := range rates {
		var sk *gamedata.Skill
		for _, x := range c.Skills {
			if x.Code == k.code {
				sk = x
				break
			}
		}
		f := calc.FormulaFor(c, b.Phase, b.Job, k.code)
		if sk == nil || f == nil {
			continue
		}
		if vs := f.Variants(); len(vs) > 1 {
			f = f.Pick(0)
		}
		x := in
		x.Lv, x.Stack = k.lv, 0
		d := calc.Damage(b, r, c, m, calc.Attack{SkillCode: k.code, Formula: f, Input: x, Element: b.Atk.Element})
		if d.Expected <= 0 {
			continue
		}
		out = append(out, Autocast{Name: sk.Name.Get(l), Lv: k.lv, Rate: min(1, float64(rate)/1000), Expected: d.Expected})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Rate*out[i].Expected > out[j].Rate*out[j].Expected })
	return out
}
