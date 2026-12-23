package calc

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"ragnarok-of-building/internal/gamedata"
)

// Skills the character casts by itself on an attack: from the gear and the
// pet (bAutoSpell, bAutoSpellOnSkill and LATAM's own rules, all in
// Result.Extra) and from the class (Invocação do Abismo, Desejo das
// Sombras).

// Autocast is a skill cast by itself on an attack.
type Autocast struct {
	Skill string  // client skill code
	Lv    int     // the level cast
	Rate  float64 // chance per attack, 0-1
	// MaxPerSec: the most casts a second that can be kept up (0 = no limit):
	// the orbs of Invocação do Abismo come back one at a time.
	MaxPerSec float64
	// Pick: only one of the casts with the same Pick happens (Desejo das
	// Sombras casts one of the copied spells); "" = its own.
	Pick string
	// Variant is the skill's formula variant (SkillFormula.Pick).
	Variant int
}

// Autocasts lists what b (computed as r) casts by itself on using the skill
// on ("" = the basic attack); magic says whether that skill does magic
// damage. Buffs are left out.
//
// The bonuses are rAthena's (pc_bonus_autospell): with no trigger flags a
// bAutoSpell goes off on the basic physical attack, near or far; BF_MAGIC
// is a spell, and BF_SKILL a skill. The rates are per attack, a Double
// Attack included, and do not depend on it landing.
func Autocasts(b Build, r Result, c *gamedata.Catalog, on string, magic bool) []Autocast {
	type key struct {
		code string
		lv   int
	}
	rates := map[key]int{}
	for k, rate := range r.Extra {
		if !strings.HasPrefix(k, "bAutoSpell") {
			continue
		}
		f := strings.Fields(k)
		switch f[0] {
		case "bAutoSpell":
			f = f[1:]
		case "bAutoSpellOnSkill":
			if on == "" || len(f) < 2 || !strings.EqualFold(strings.Trim(f[1], `"`), on) {
				continue
			}
			f = f[2:]
		default:
			continue // when hit
		}
		if len(f) < 2 {
			continue
		}
		code := strings.Trim(f[0], `"`)
		lv, err := strconv.Atoi(f[1])
		if err != nil || lv <= 0 || autoSelf[code] {
			continue
		}
		flag, trigger := 1, ""
		for _, x := range f[2:] {
			if n, ok := strings.CutPrefix(x, "@"); ok {
				flag, _ = strconv.Atoi(n)
			} else {
				trigger = x
			}
		}
		// Bit 1 of the flag says whether the cast aims at the enemy or at the
		// user: a damaging spell aimed at the user (Cristal Invernal's Chuva
		// de Meteoros) still hits the monsters around, so it does not matter
		// here; the buffs have no damage formula.
		if onSkill := strings.HasPrefix(k, "bAutoSpellOnSkill"); !onSkill && !autoTriggers(trigger, on != "", magic, r.Ranged) {
			continue
		}
		if flag&2 != 0 { // a random level up to lv
			lv = (lv + 1) / 2
		}
		if rate > 0 {
			rates[key{code, lv}] += rate
		}
	}
	var out []Autocast
	for k, rate := range rates {
		out = append(out, Autocast{Skill: k.code, Lv: k.lv, Rate: min(1, float64(rate)/1000)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Skill != out[j].Skill {
			return out[i].Skill < out[j].Skill
		}
		return out[i].Lv < out[j].Lv
	})
	if on == "" {
		out = append(out, classAutocasts(b, r, c)...)
	}
	frostedJack(out)
	return out
}

// frostedJack: Zero Absoluto leaves Calafrio on the target for 10 s, and
// Esquife de Gelo does more damage under it: a build that casts both casts
// it under Calafrio (recording of 2026-12-15: every Esquife but the first).
func frostedJack(out []Autocast) {
	if !slices.ContainsFunc(out, func(a Autocast) bool { return a.Skill == "WL_FROSTMISTY" }) {
		return
	}
	for i := range out {
		if out[i].Skill == "WL_JACKFROST" {
			out[i].Variant = jackFrosted
		}
	}
}

// jackFrosted is Esquife de Gelo's variant on a target with Calafrio.
const jackFrosted = 1

// autoSelf are buffs with a damage formula of their own: cast by an item
// they go on the user and do no damage.
var autoSelf = map[string]bool{"ABC_FROM_THE_ABYSS": true}

// autoTriggers reports whether a bAutoSpell with the BF_* flags goes off on
// the attack.
func autoTriggers(flags string, skill, magic, ranged bool) bool {
	fs := strings.Split(flags, "|")
	has := func(f string) bool { return slices.Contains(fs, f) }
	weapon, spell := has("BF_WEAPON"), has("BF_MAGIC")
	if !weapon && !spell && !has("BF_MISC") {
		weapon = true
	}
	normal, onSkill := has("BF_NORMAL"), has("BF_SKILL")
	if !normal && !onSkill {
		normal, onSkill = weapon, spell || has("BF_MISC")
	}
	if magic && !spell || !magic && !weapon {
		return false
	}
	if skill && !onSkill || !skill && !normal {
		return false
	}
	short, long := has("BF_SHORT"), has("BF_LONG")
	return short == long || ranged == long
}

// shadowSpells are the spells Desejo das Sombras can cast (rAthena's
// IsAutoShadowSpell; bROWiki: no 3rd class, expanded or Holy spells), the
// ones that do damage.
var shadowSpells = map[string]bool{
	"MG_NAPALMBEAT": true, "MG_SOULSTRIKE": true, "MG_COLDBOLT": true, "MG_FROSTDIVER": true, "MG_FIREBALL": true,
	"MG_FIREWALL": true, "MG_FIREBOLT": true, "MG_LIGHTNINGBOLT": true, "MG_THUNDERSTORM": true,
	"WZ_FIREPILLAR": true, "WZ_SIGHTRASHER": true, "WZ_METEOR": true, "WZ_JUPITEL": true, "WZ_VERMILION": true,
	"WZ_WATERBALL": true, "WZ_FROSTNOVA": true, "WZ_STORMGUST": true, "WZ_EARTHSPIKE": true, "WZ_HEAVENDRIVE": true,
}

// shadowRate is Desejo das Sombras's chance per level, in % (the client's
// table: it drops to 12% at level 9 and is 15% at 10).
var shadowRate = [...]int{28, 26, 24, 22, 20, 18, 16, 14, 12, 15}

// classAutocasts are the class's own casts on a basic attack.
//
// Invocação do Abismo (bROWiki; a Mandraque replay of 23/12/2026 had 30
// orbs and 9 Fendas in 202 attacks): 3% per level to throw an orb, one orb
// back every 3.5 − 0.5/level seconds, and 1% per level of Fenda do Abismo
// learned to cast it. rAthena's 25% and 20% are its own guesses.
func classAutocasts(b Build, r Result, c *gamedata.Catalog) []Autocast {
	var out []Autocast
	if lv := b.Atk.States[stateKey("From the Abyss")]; lv > 0 {
		out = append(out, Autocast{Skill: "ABC_FROM_THE_ABYSS", Lv: lv, Rate: 0.03 * float64(lv), MaxPerSec: 1 / (3.5 - 0.5*float64(lv))})
		if sq := learnedLv(b, c, "ABC_ABYSS_SQUARE"); sq > 0 {
			a := Autocast{Skill: "ABC_ABYSS_SQUARE", Lv: sq, Rate: 0.01 * float64(sq)}
			if !r.Ranged { // it opens under the target: a melee attacker stands in it
				a.Variant = squareInside
			}
			out = append(out, a)
		}
	}
	if lv := b.Atk.States[stateKey("Auto Shadow Spell")]; lv > 0 && lv <= len(shadowRate) {
		for id, have := range b.Skills {
			if s := c.Skills[id]; s != nil && have > 0 && shadowSpells[s.Code] {
				out = append(out, Autocast{Skill: s.Code, Lv: min(have, (lv+5)/2), Rate: float64(shadowRate[lv-1]) / 100, Pick: "shadow"})
			}
		}
	}
	return out
}

// CastFormula is FormulaFor for a skill cast by itself, which may be
// another class's (Onda Psíquica from a Renegado's shadow gear): the job's
// own formula, or else any class's.
func CastFormula(c *gamedata.Catalog, phase string, jobID int, code string) *SkillFormula {
	if f := FormulaFor(c, phase, jobID, code); f != nil {
		return f
	}
	anyFormulaOnce.Do(func() {
		jobs := make([]string, 0, len(latamByJob))
		for j := range latamByJob {
			jobs = append(jobs, j)
		}
		slices.Sort(jobs) // the same one every run
		for _, j := range jobs {
			for k, f := range latamByJob[j] {
				if anyFormula[k] == nil {
					anyFormula[k] = f
				}
			}
		}
	})
	if f := anyFormula[code]; f != nil {
		return f
	}
	return castOnly[code]
}

var (
	anyFormula     = map[string]*SkillFormula{}
	anyFormulaOnce sync.Once
	skillCodes     sync.Map // *gamedata.Catalog -> map[string]*gamedata.Skill
)

// SkillByCode finds a skill by its client code (nil when unknown).
func SkillByCode(c *gamedata.Catalog, code string) *gamedata.Skill {
	m, ok := skillCodes.Load(c)
	if !ok {
		all := make(map[string]*gamedata.Skill, len(c.Skills))
		for _, s := range c.Skills {
			all[s.Code] = s
		}
		m, _ = skillCodes.LoadOrStore(c, all)
	}
	return m.(map[string]*gamedata.Skill)[code]
}

// latamTrigger is a LATAM autocast rule's trigger as rAthena's flags.
var latamTrigger = map[string]string{
	"physical-attack": "BF_WEAPON", "physical-hit": "BF_WEAPON",
	"melee-physical-attack": "BF_WEAPON|BF_SHORT", "melee-physical-hit": "BF_WEAPON|BF_SHORT",
	"ranged-physical-hit": "BF_WEAPON|BF_LONG", "magic-attack": "BF_MAGIC",
}

// addAutocasts reads a worn item's (or card's) LATAM autocast rules
// (Item.LatamAuto), kept until overAutocasts. Sets are in them too.
func (e *latamEnv) addAutocasts(it *gamedata.Item, id int, slot string, main bool, refine int) {
	for i, a := range it.LatamAuto {
		s, flags := e.c.Skills[a.Skill], latamTrigger[a.Trigger]
		if s == nil || flags == "" {
			continue
		}
		if e.auto == nil {
			e.auto = map[string]map[string]int{}
		}
		if e.auto[s.Code] == nil {
			e.auto[s.Code] = map[string]int{}
		}
		attr := "auto" + strconv.Itoa(i)
		pos := latamPosOf[slot]
		rate := e.evalScript(map[string][]string{attr: a.Chance}, id, pos, main, refine, true)[attr]
		lv := 0
		for _, l := range a.Level {
			lv = max(lv, int(e.line(pos, main, refine, l)))
		}
		switch have := e.b.Skills[a.Skill]; a.Mode {
		case "highest-learned":
			lv = max(lv, have)
		case "learned-only":
			lv = have
		}
		if rate > 0 && lv > 0 {
			e.auto[s.Code]["bAutoSpell "+s.Code+" "+strconv.Itoa(lv)+" @1 "+flags] += int(rate*10 + 0.5)
		}
	}
}

// overAutocasts puts the LATAM rules over the rAthena scripts' bAutoSpell of
// the same skills, whose rates are often kRO's or a guess (Manopla Sombria
// de Apoio Sinistro: 7% on LATAM, 0.1% there), in the build's bonuses and
// in what each set is shown to give.
func (e *latamEnv) overAutocasts(extra map[string]int, sets []ComboEffect) {
	for code, rules := range e.auto {
		drop := func(m map[string]int) (n int) {
			for k := range m {
				if strings.HasPrefix(k, "bAutoSpell "+code+" ") {
					delete(m, k)
					n++
				}
			}
			return n
		}
		drop(extra)
		for k, v := range rules {
			extra[k] += v
		}
		for _, s := range sets {
			if drop(s.Extra) == 1 && len(rules) == 1 {
				for k, v := range rules {
					s.Extra[k] = v
				}
			}
		}
	}
}
