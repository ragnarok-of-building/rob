package calc

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"ragnarok-of-building/internal/gamedata"
)

// Skills whose one use hits in several ways, or drops its hits on random
// cells, so how many reach the target varies: Chuva de Meteoritos' falls and
// the explosions after them. Their formula's Parts say what a use is made
// of; the damage of a use is every part times the hits of it that land.

// Part is one kind of hit of a skill.
type Part struct {
	Name string
	F    *SkillFormula // one hit
	// Max is how many hits a use has; Def how many land on a target
	// standing still in the middle (nil = all of them).
	Max, Def func(lv int) int
}

// PartHits is how many hits of a part count, for the pickers.
type PartHits struct {
	Name   string
	N, Max int
}

// PartHits lists the skill's parts with the hits that count: in.Landed's
// when the user picked them, else the usual ones. Nil without parts.
func (f *SkillFormula) PartHits(in FormulaInput) []PartHits {
	if f == nil || len(f.Parts) == 0 {
		return nil
	}
	out := make([]PartHits, len(f.Parts))
	picked := 0
	for i, p := range f.Parts {
		out[i] = PartHits{Name: p.Name, Max: p.Max(in.Lv)}
		if len(in.Landed) == len(f.Parts) {
			out[i].N = clamp(in.Landed[i], 0, out[i].Max)
			picked += out[i].N
		}
	}
	if picked > 0 {
		return out
	}
	for i, p := range f.Parts { // nothing picked (or no hit at all)
		out[i].N = out[i].Max
		if p.Def != nil {
			out[i].N = clamp(p.Def(in.Lv), 0, out[i].Max)
		}
	}
	return out
}

// partsDamage is the damage of a use of a skill made of parts.
func partsDamage(b Build, r Result, c *gamedata.Catalog, m *gamedata.Monster, a Attack) DamageResult {
	d := DamageResult{HitChance: 100}
	for i, ph := range a.Formula.PartHits(a.Input) {
		if ph.N == 0 {
			continue
		}
		one := a
		one.Formula, one.Hits = a.Formula.Parts[i].F, 1
		x := Damage(b, r, c, m, one)
		n := int64(ph.N)
		d.Min, d.Max, d.Avg = d.Min+x.Min*n, d.Max+x.Max*n, d.Avg+x.Avg*n
		d.Expected += x.Expected * float64(n)
		d.Ratio += x.Ratio * float64(n)
		d.Hits += ph.N
		d.Element, d.EleAtkPct, d.HitChance = x.Element, x.EleAtkPct, x.HitChance
		d.Steps = append(d.Steps, Step{ph.Name, ""})
		d.Steps = append(d.Steps, x.Steps...)
		if ph.N > 1 {
			d.Steps = append(d.Steps, Step{"Golpes", fmt.Sprintf("%d × %d = %d", x.Avg, n, x.Avg*n)})
		}
		for _, s := range x.Notes {
			if !slices.Contains(d.Notes, s) {
				d.Notes = append(d.Notes, s)
			}
		}
	}
	if d.Avg > 0 {
		d.Steps = append(d.Steps, Step{"Total por uso", strconv.FormatInt(d.Avg, 10)})
		d.HitsToKill = int(math.Ceil(float64(m.HP) / float64(d.Avg)))
	}
	return d
}

// withTotal puts a "Total por uso" line, made of parts, before the skill's
// single lines. The line that was first goes last: a build saved with the
// second one keeps it, one saved with the first gets the total.
func withTotal(job, code string, parts ...Part) {
	first := latamByJob[job][code]
	if first == nil {
		return
	}
	total := &SkillFormula{Code: first.Code, Name: first.Name, Magic: first.Magic, Element: first.Element,
		CritRate: 1, CritDmg: 1, Rebalanced: first.Rebalanced, Source: first.Source, Variant: "Total por uso", Parts: parts}
	total.Ratio = func(in FormulaInput) float64 {
		sum := 0.0
		for i, ph := range total.PartHits(in) {
			sum += math.Floor(parts[i].F.Ratio(in)) * float64(ph.N)
		}
		return sum
	}
	total.Hits = func(in FormulaInput) int {
		n := 0
		for _, ph := range total.PartHits(in) {
			n += ph.N
		}
		return n
	}
	alts := first.Alts
	first.Alts = nil
	total.Alts = append(slices.Clone(alts), first)
	latamByJob[job][code] = total
}

// lineOf is the skill's line called variant, as one hit of it.
func lineOf(job, code, variant string) *SkillFormula {
	for _, v := range latamByJob[job][code].Variants() {
		if v.Variant == variant {
			one := *v
			one.Hits, one.Alts, one.Partial = nil, nil, ""
			return &one
		}
	}
	panic("calc: " + code + " has no line " + variant)
}
