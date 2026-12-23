package calc

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"ragnarok-of-building/internal/gamedata"
	"ragnarok-of-building/internal/script"
)

// buffBonusNames are the bonuses the buffs may give: the ones Compute and
// the damage engine read.
var buffBonusNames = map[string]bool{}

func init() {
	for _, n := range strings.Fields(`bMagicTaken bStr bAgi bVit bInt bDex bLuk bAllStats bPow bSta bWis bSpl bCon bCrt
		bHit bFlee bCritical bCRate bHPlus bCritAtkRate bAspd bAspdRate bAspdFixed bAtk bBaseAtk bMatk bPAtk bSMatk bDef bMdef
		bRes bMRes bMaxHPrate bMaxSPrate bAtkRate bMatkRate bShortAtkRate bLongAtkRate
		bIgnoreDefRaceRate bIgnoreMdefRaceRate bIgnoreResRaceRate bIgnoreMresRaceRate bAddRace bAddEle bMagicAddEle bMagicAtkEle
		bVariableCastrate bDelayrate bFixedCastrate bFixedCast`) {
		buffBonusNames[n] = true
	}
}

func TestBuffsChangeStats(t *testing.T) {
	// An Archer-like job: Concentrar counts only for a class that learns it.
	c := &gamedata.Catalog{Jobs: map[int]*gamedata.Job{0: {ID: 0, MaxBaseLv: 99, MaxJobLv: 10, Parent: -1,
		BaseHP: make([]int, 99), BaseSP: make([]int, 99), JobBonus: make([][12]int, 11), BaseASPD: map[string]int{"Fist": 40},
		Tree: map[int]int{0: 45}}},
		Skills: map[int]*gamedata.Skill{45: {ID: 45, Code: "AC_CONCENTRATION", MaxLv: 10}}}
	b := Build{Job: 0, BaseLv: 50, JobLv: 1, Stats: [6]int{50, 50, 50, 50, 50, 50}}
	plain := Compute(b, c)
	b.Buffs = map[string]int{"blessing": 10, "incagi": 10, "gloria": 1, "concentration": 10, "food_str": 20, "nope": 3}
	Normalize(&b, c)
	if _, ok := b.Buffs["nope"]; ok {
		t.Error("unknown buff kept")
	}
	r := Compute(b, c)
	diff := func(i int) int { return r.FinalStats()[i] - plain.FinalStats()[i] }
	// STR: Bênção 10 + comida 20; AGI: Aumentar Agilidade 12 + Concentrar 12% of 50 = 6;
	// DEX: Bênção 10 + 6; LUK: Glória 30.
	if diff(STR) != 30 || diff(AGI) != 18 || diff(DEX) != 16 || diff(LUK) != 30 || diff(INT) != 10 {
		t.Errorf("stat changes STR %d AGI %d DEX %d INT %d LUK %d", diff(STR), diff(AGI), diff(DEX), diff(INT), diff(LUK))
	}
	if r.HIT <= plain.HIT+20 {
		t.Errorf("HIT %d -> %d: Bênção gives +20 plus DEX/LUK", plain.HIT, r.HIT)
	}
	// A class without the skill drops it.
	j := *c.Jobs[0]
	j.Tree = nil
	b.Buffs["concentration"] = 10
	Normalize(&b, &gamedata.Catalog{Jobs: map[int]*gamedata.Job{0: &j}, Skills: c.Skills})
	if _, ok := b.Buffs["concentration"]; ok {
		t.Error("Concentrar kept on a class that does not learn it")
	}
}

// Ritmo Contagiante and the typed times of Outros reach the status: ASPD %,
// flat ASPD, variable cast, fixed cast (% and ms) and the after-cast delay,
// the reductions typed as positive numbers.
func TestBuffTimes(t *testing.T) {
	c := &gamedata.Catalog{Jobs: map[int]*gamedata.Job{0: {ID: 0, MaxBaseLv: 99, MaxJobLv: 10, Parent: -1,
		BaseHP: make([]int, 99), BaseSP: make([]int, 99), JobBonus: make([][12]int, 11), BaseASPD: map[string]int{"Fist": 40}}}}
	b := Build{Job: 0, BaseLv: 50, JobLv: 1, Stats: [6]int{50, 50, 50, 50, 50, 50}}
	plain := Compute(b, c)
	b.Buffs = map[string]int{"swingdance": 5, "x_after": 10, "x_aspdrate": 7, "x_aspd": 2, "x_varcast": 15, "x_fixcast": 20, "x_fixcastms": 300}
	Normalize(&b, c)
	r := Compute(b, c)
	want := map[string]int{"bAspdRate": 25 + 7, "bAspd": 2, "bFixedCastrate": -30 - 20, "bFixedCast": -300, "bDelayrate": -10, "bVariableCastrate": -15}
	for k, v := range want {
		if got := r.Bonuses[k] - plain.Bonuses[k]; got != v {
			t.Errorf("%s %+d, want %+d", k, got, v)
		}
	}
	if r.ASPD <= plain.ASPD {
		t.Errorf("ASPD %d -> %d", plain.ASPD, r.ASPD)
	}
	// With Domínio Musical 10: 5 × 5 + 10 (bROWiki); the fixed cast stays.
	b.Buffs = map[string]int{"swingdance": 105}
	Normalize(&b, c)
	r = Compute(b, c)
	if r.Bonuses["bAspdRate"]-plain.Bonuses["bAspdRate"] != 35 || r.Bonuses["bFixedCastrate"]-plain.Bonuses["bFixedCastrate"] != -30 {
		t.Errorf("Ritmo Contagiante 5 with Domínio Musical 10: ASPD %+d%%, fixed cast %+d%%, want +35%%, −30%%",
			r.Bonuses["bAspdRate"]-plain.Bonuses["bAspdRate"], r.Bonuses["bFixedCastrate"]-plain.Bonuses["bFixedCastrate"])
	}
}

// Every value of every buff gives at least one bonus, and nothing the
// script reader does not understand.
func TestEveryBuffValueGivesBonuses(t *testing.T) {
	base := [6]int{100, 100, 100, 100, 100, 100}
	for _, d := range Buffs {
		var vals []int
		switch {
		case d.Choices != nil:
			for _, c := range d.Choices[1:] {
				var v int
				fmt.Sscan(c[0], &v)
				vals = append(vals, v)
			}
		case d.Max > 0:
			vals = []int{1, d.Max}
		default:
			vals = []int{1}
		}
		for _, v := range vals {
			src := d.Script(v, base)
			res := script.Eval(src, script.Context{BaseLv: 200, JobLv: 50})
			if len(res.Bonus)+len(res.Extra) == 0 {
				t.Errorf("%s=%d: no bonus from %q", d.Key, v, src)
			}
			if res.Skipped > 0 {
				t.Errorf("%s=%d: %d statement(s) not understood in %q", d.Key, v, res.Skipped, src)
			}
			for k := range res.Bonus {
				if !buffBonusNames[k] {
					t.Errorf("%s=%d: %s is not read by the calculator", d.Key, v, k)
				}
			}
			for k := range res.Extra {
				if !buffBonusNames[strings.Fields(k)[0]] {
					t.Errorf("%s=%d: %s is not read by the calculator", d.Key, v, k)
				}
			}
		}
	}
}

func TestExclusiveBuffs(t *testing.T) {
	b := Build{Buffs: map[string]int{"whistle": 10, "assassincross": 10, "soul_fairy": 1, "soul_falcon": 1, "humming": 5, "moonlit": 99, "interlude": 7}}
	normalizeBuffs(&b)
	for k, want := range map[string]int{"whistle": 10, "assassincross": 0, "soul_fairy": 1, "soul_falcon": 0, "humming": 5, "moonlit": 17, "interlude": 7} {
		if b.Buffs[k] != want {
			t.Errorf("%s = %d, want %d (%v)", k, b.Buffs[k], want, b.Buffs)
		}
	}
}

// The skill codes name client skills (their names label the buffs).
func TestBuffSkillsExist(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	codes := map[string]bool{}
	for _, s := range c.Skills {
		codes[s.Code] = true
	}
	for _, d := range Buffs {
		if d.Skill != "" && !codes[d.Skill] {
			t.Errorf("%s: skill %s not in the client", d.Key, d.Skill)
		}
	}
}

// Every generated class buff gives bonuses the calculator reads.
func TestClassBuffScripts(t *testing.T) {
	names := map[string]bool{"bAddSize": true, "bIgnoreDefClassRate": true, "bMagicAddRace": true, "bSkillAtk": true, "bNoSizeFix": true,
		"bMasteryAtk": true} // damage.go: added after the ATK multipliers
	for k := range buffBonusNames {
		names[k] = true
	}
	n := 0
	for job, bs := range latamClassBuffs {
		for _, b := range bs {
			for v, src := range b.Scripts {
				n++
				_, onRatio := ratioBuffs[b.Skill]
				if (b.Name == maximizePower || onRatio) && src == "" { // works on the damage itself
					continue
				}
				res := script.Eval(src, script.Context{BaseLv: 200, JobLv: 50})
				if res.Skipped > 0 || len(res.Bonus)+len(res.Extra) == 0 {
					t.Errorf("%s %s=%d: %q gives %v %v (skipped %d)", job, b.Name, v, src, res.Bonus, res.Extra, res.Skipped)
				}
				for k := range res.Bonus {
					if !names[k] {
						t.Errorf("%s %s: %s is not read by the calculator", job, b.Name, k)
					}
				}
				for k := range res.Extra {
					if !names[strings.Fields(k)[0]] {
						t.Errorf("%s %s: %s is not read by the calculator", job, b.Name, k)
					}
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no class buffs generated")
	}
}

// A class buff turned on in the attack states changes the status window.
func TestClassBuffApplies(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	var job int
	for id, j := range c.Jobs {
		if j.Code == "JT_BIOLO" {
			job = id
		}
	}
	b := Build{Job: job, BaseLv: 250, JobLv: 50, Stats: [6]int{1, 1, 1, 1, 1, 1}}
	Normalize(&b, c)
	plain := Compute(b, c)
	b.Atk.States = map[string]int{stateKey("Tempering"): 10}
	Normalize(&b, c)
	if b.Atk.States[stateKey("Tempering")] != 10 {
		t.Fatalf("Tempering dropped by Normalize: %v", b.Atk.States)
	}
	if r := Compute(b, c); r.Bonuses["bPAtk"]-plain.Bonuses["bPAtk"] != 15 {
		t.Errorf("Tempering 10: P.ATK bonus %d -> %d, want +15", plain.Bonuses["bPAtk"], r.Bonuses["bPAtk"])
	}
}

// Every generated passive effect gives bonuses the calculator reads.
func TestClassPassiveScripts(t *testing.T) {
	names := map[string]bool{"bAddSize": true, "bIgnoreDefClassRate": true, "bMagicAddRace": true, "bSkillAtk": true,
		"bMasteryAtk": true, "bMasteryAtkRace": true, "bMasteryAtkEle": true, "bMaxHP": true, "bMaxSP": true}
	for k := range buffBonusNames {
		names[k] = true
	}
	n := 0
	for job, ps := range latamClassPassives {
		for _, p := range ps {
			for lv, effs := range p.Levels {
				for _, e := range effs {
					n++
					res := script.Eval(e[1], script.Context{})
					if res.Skipped > 0 || len(res.Bonus)+len(res.Extra) == 0 {
						t.Errorf("%s %s Nv%d: %q gives nothing", job, p.Name, lv, e[1])
					}
					for k := range res.Bonus {
						if !names[k] {
							t.Errorf("%s %s: %s is not read by the calculator", job, p.Name, k)
						}
					}
					for k := range res.Extra {
						if !names[strings.Fields(k)[0]] {
							t.Errorf("%s %s: %s is not read by the calculator", job, p.Name, k)
						}
					}
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no passives generated")
	}
}

// Perícia com Espada 10 learned: +40 mastery ATK with a sword, none with a spear.
func TestSwordMasteryPassive(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	var job, sm int
	for id, j := range c.Jobs {
		if j.Code == "JT_KNIGHT" {
			job = id
		}
	}
	for id, s := range c.Skills {
		if s.Code == "SM_SWORD" {
			sm = id
		}
	}
	b := Build{Job: job, BaseLv: 99, JobLv: 50, Skills: map[int]int{sm: 10}}
	bonus, extra := map[string]int{}, map[string]int{}
	applyClassPassives(&b, c, "1hSword", bonus, extra)
	if bonus["bMasteryAtk"] != 40 {
		t.Errorf("sword: mastery %d, want 40 (%v)", bonus["bMasteryAtk"], bonus)
	}
	bonus = map[string]int{}
	applyClassPassives(&b, c, "1hSpear", bonus, extra)
	if bonus["bMasteryAtk"] != 0 {
		t.Errorf("spear: mastery %d, want 0", bonus["bMasteryAtk"])
	}
}

// Inquisidor: the Mantras come from the client description (LATAM values,
// Mantra da Energia ASPD +5) and exclude each other; Caminhos da Fé counts
// with knuckles at the learned level.
func TestInquisitorFromClientDescriptions(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	var job int
	for id, j := range c.Jobs {
		if j.Code == "JT_INQUISITOR" {
			job = id
		}
	}
	skill := map[string]int{}
	for id, s := range c.Skills {
		skill[s.Code] = id
	}
	bufs := map[string]ClassBuff{}
	for _, cb := range ClassBuffsFor(c, job) {
		bufs[cb.Skill] = cb
	}
	for code, want := range map[string]string{
		"IQ_POWERFUL_FAITH": "bonus bAtk,30; bonus bPAtk,15;",
		"IQ_FIRM_FAITH":     "bonus bMaxHPrate,10; bonus bRes,40;",
		"IQ_SINCERE_FAITH":  "bonus bAspd,5; bonus bPerfectHitRate,20;",
	} {
		cb, ok := bufs[code]
		if !ok || cb.Scripts[5] != want || cb.Excl == "" {
			t.Errorf("%s: %+v, want Nv5 %q in an exclusive group", code, cb, want)
		}
	}
	b := Build{Job: job, BaseLv: 250, JobLv: 50, Skills: map[int]int{skill["IQ_WILL_OF_FAITH"]: 10, skill["MO_IRONHAND"]: 10},
		Atk: AttackChoice{States: map[string]int{bufs["IQ_POWERFUL_FAITH"].Key: 5, bufs["IQ_FIRM_FAITH"].Key: 5}}}
	Normalize(&b, c)
	n := 0
	for _, k := range []string{bufs["IQ_POWERFUL_FAITH"].Key, bufs["IQ_FIRM_FAITH"].Key} {
		if b.Atk.States[k] != 0 {
			n++
		}
	}
	if n != 1 {
		t.Errorf("two Mantras kept: %v", b.Atk.States)
	}
	bonus, extra := map[string]int{}, map[string]int{}
	applyClassPassives(&b, c, "Knuckle", bonus, extra)
	if extra["bAddRace RC_Demon"] != 12 || bonus["bMasteryAtk"] != 30 {
		t.Errorf("knuckle passives: %v %v", bonus, extra)
	}
	bonus, extra = map[string]int{}, map[string]int{}
	applyClassPassives(&b, c, "Book", bonus, extra)
	if extra["bAddRace RC_Demon"] != 0 || bonus["bMasteryAtk"] != 0 {
		t.Errorf("book: %v %v", bonus, extra)
	}
}

// Esferas Espirituais: 3 mastery ATK a sphere, added after the ATK
// multipliers (rAthena's battle_get_spiritball_damage into masteryAtk), not
// equipment ATK. An Inquisidor replay (2026-11-29, 15 spheres) checks it:
// as equipment ATK, Fogueira Espiritual came out 2% over the game.
func TestSpiritSpheresAreMasteryATK(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	var job int
	for id, j := range c.Jobs {
		if j.Code == "JT_INQUISITOR" {
			job = id
		}
	}
	b := Build{Job: job, BaseLv: 250, JobLv: 50, Atk: AttackChoice{States: map[string]int{stateKey("Total Spirit"): 15}}}
	Normalize(&b, c)
	if b.Atk.States[stateKey("Total Spirit")] != 15 {
		t.Fatalf("spheres not kept: %v", b.Atk.States)
	}
	bonus, extra := map[string]int{}, map[string]int{}
	applyClassBuffs(&b, c, bonus, extra)
	if bonus["bMasteryAtk"] != 45 || bonus["bAtk"] != 0 {
		t.Errorf("15 spheres: %v, want bMasteryAtk 45 and no bAtk", bonus)
	}

	// An Inquisidor has 15 by default; "—" turns them off.
	key := stateKey("Total Spirit")
	d := Build{Job: job, BaseLv: 250, JobLv: 50}
	Normalize(&d, c)
	if d.Atk.States[key] != 15 {
		t.Errorf("default spheres: %v, want 15", d.Atk.States)
	}
	off := Build{Job: job, BaseLv: 250, JobLv: 50, Atk: AttackChoice{States: map[string]int{key: autoOff}}}
	Normalize(&off, c)
	in := FormulaInput{States: off.Atk.States}
	if off.Atk.States[key] != autoOff || in.Active("Total Spirit") || in.ActiveLv("Total Spirit") != 0 {
		t.Errorf("spheres turned off: %v", off.Atk.States)
	}
	if hits := latamByJob["JT_INQUISITOR"]["IQ_THIRD_FLAME_BOMB"].Hits(in); hits != 1 {
		t.Errorf("Fogueira without spheres: %d hits, want 1", hits)
	}
	// Not for a Shura.
	for id, j := range c.Jobs {
		if j.Code == "JT_SURA" {
			s := Build{Job: id, BaseLv: 175, JobLv: 60}
			Normalize(&s, c)
			if s.Atk.States[key] != 0 {
				t.Errorf("Shura spheres by default: %v", s.Atk.States)
			}
		}
	}
}

// Poema de Bragi 10: Conjuração Variável −20% and Pós-Conjuração −30%,
// added to the items' rates.
func TestPoemOfBragi(t *testing.T) {
	c := &gamedata.Catalog{Jobs: map[int]*gamedata.Job{0: {ID: 0, MaxBaseLv: 99, MaxJobLv: 10, Parent: -1,
		BaseHP: make([]int, 99), BaseSP: make([]int, 99), JobBonus: make([][12]int, 11), BaseASPD: map[string]int{"Fist": 40}}}}
	b := Build{Job: 0, BaseLv: 50, JobLv: 1, Stats: [6]int{1, 1, 1, 1, 1, 1}, Buffs: map[string]int{"poembragi": 10}}
	Normalize(&b, c)
	r := Compute(b, c)
	if got := r.Bonuses["bVariableCastrate"]; got != -20 {
		t.Errorf("bVariableCastrate %d, want -20", got)
	}
	if got := r.Bonuses["bDelayrate"]; got != -30 {
		t.Errorf("bDelayrate %d, want -30", got)
	}
	if ci := r.Cast(); ci.ItemPct != 20 {
		t.Errorf("cast reduction from bonuses %v%%, want 20%%", ci.ItemPct)
	}
	// One bard song at a time: Bragi and Assovio share the group.
	b.Buffs["whistle"] = 10
	Normalize(&b, c)
	if b.Buffs["poembragi"] != 0 && b.Buffs["whistle"] != 0 {
		t.Errorf("Bragi and Assovio both on: %v", b.Buffs)
	}
}
