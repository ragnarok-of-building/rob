package view

import (
	"fmt"
	"sort"
	"strings"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
	"ragnarok-of-building/internal/replay"
)

const maxReplayUpload = 16 << 20

type classFamily struct {
	Name string
	Jobs []jobOption
}

// classFamilies groups the playable classes by their first class
// (Espadachim, Mago, ...), families by their lowest job ID.
func (s *Server) classFamilies(l string, current int) []classFamily {
	c := s.opt.Catalog
	hidden := s.hiddenJobs(l, current)
	families := map[string]*classFamily{}
	var order []string
	for _, j := range c.Jobs {
		if len(j.Tree) == 0 || !j.HasStats() || j.Name.Get(l) == "" || hidden[j.ID] {
			continue
		}
		chain := c.Chain(j.ID)
		key := "Outras"
		if len(chain) > 1 {
			key = c.Jobs[chain[1]].Name.Get(l)
		}
		f := families[key]
		if f == nil {
			f = &classFamily{Name: key}
			families[key] = f
			order = append(order, key)
		}
		f.Jobs = append(f.Jobs, jobOption{ID: j.ID, Name: j.Name.Get(l)})
	}
	var out []classFamily
	for _, k := range order {
		f := families[k]
		sort.Slice(f.Jobs, func(i, k int) bool { return f.Jobs[i].ID < f.Jobs[k].ID })
		out = append(out, *f)
	}
	// Families are listed by their lowest job ID (1st classes first).
	sort.SliceStable(out, func(i, k int) bool {
		if (out[i].Name == "Outras") != (out[k].Name == "Outras") {
			return out[k].Name == "Outras"
		}
		return out[i].Jobs[0].ID < out[k].Jobs[0].ID
	})
	return out
}

// importReplay reads a .rrf: the build it shows (normalized), notes for the
// player (translated) and the damage window (nil without damage data).
func (s *Server) importReplay(buf []byte, l string) (calc.Build, []string, *rdmgView, error) {
	snap, err := replay.Decode(buf)
	if err != nil {
		return calc.Build{}, nil, nil, err
	}
	b, notes := replay.ToBuild(snap, s.opt.Catalog)
	b.Target = replayTarget(snap, s.opt.Catalog)
	notes = append(notes, calc.Normalize(&b, s.opt.Catalog)...)
	notes = append(notes, missingTraits(&b, snap, s.opt.Catalog)...)
	for i := range notes {
		notes[i] = tr(l, notes[i])
	}
	return b, notes, replayDamageView(snap, s.opt.Catalog, l), nil
}

// missingTraits handles a recording that carried some of the traits only.
// CON gives HIT +2, and P.ATQ and S.ATQM +1 per 5 points: when the game's
// three values are above the calculator's by exactly what one CON gives,
// that is the CON. The traits still missing go in a note.
func missingTraits(b *calc.Build, snap *replay.Snapshot, c *gamedata.Catalog) []string {
	if j := c.Jobs[b.Job]; j == nil || !j.Fourth || len(snap.Traits) == 0 {
		return nil
	}
	var notes []string
	has := func(i int) bool { _, ok := snap.Traits[i]; return ok }
	found := false
	hit, ok1 := snap.Params[replay.ParamHIT]
	patk, ok2 := snap.Params[replay.ParamPATK]
	smatk, ok3 := snap.Params[replay.ParamSMATK]
	if !has(calc.CON) && has(calc.POW) && has(calc.SPL) && ok1 && ok2 && ok3 {
		try := b.Clone()
		try.Traits[calc.CON] = (hit - calc.Compute(*b, c).HIT) / 2
		if con := try.Traits[calc.CON]; con >= 5 && con <= 110 {
			if r := calc.Compute(try, c); r.HIT == hit && r.PATK == patk && r.SMATK == smatk {
				b.Traits[calc.CON], found = con, true
				notes = append(notes, fmt.Sprintf("CON %d, que a gravação não trouxe, saiu do HIT, P.ATQ e S.ATQM gravados.", con))
			}
		}
	}
	var missing []string
	for i, n := range []string{"POW", "STA", "WIS", "SPL", "CON", "CRT"} {
		if !has(i) && !(i == calc.CON && found) {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		notes = append(notes, fmt.Sprintf("A gravação não trouxe estes traços: %s. Confira-os na janela de atributos.", strings.Join(missing, ", ")))
	}
	return notes
}

// replayTarget is the monster the recording character damaged the most
// (the summary lists them most damaged first), or the neutral dummy.
func replayTarget(snap *replay.Snapshot, c *gamedata.Catalog) int {
	for _, d := range snap.Damage {
		if !d.Self {
			continue
		}
		for _, m := range d.Monsters {
			if c.Monster(m.Mob) != nil {
				return m.Mob
			}
		}
	}
	return DefaultTarget(c)
}

// listedTiers are the class tiers offered in class lists: 3rd and 4th
// classes (endgame builds); the others only show when the build is one.
var listedTiers = map[string]bool{"Third": true, "Third_Upper": true, "Fourth": true}

// hiddenJobs are the classes left out of class lists, unless one is the
// build's own class (current):
//   - classes below the 3rd (first, second, transcendent, baby 3rd ...);
//   - when two classes share a name (a 3rd job and its transcendent
//     version, e.g. JT_RUNE_KNIGHT and JT_RUNE_KNIGHT_H), the
//     non-transcendent one.
func (s *Server) hiddenJobs(l string, current int) map[int]bool {
	byName := map[string][]*gamedata.Job{}
	for _, j := range s.opt.Catalog.Jobs {
		if len(j.Tree) == 0 || !j.HasStats() || j.Name.Get(l) == "" {
			continue
		}
		byName[j.Name.Get(l)] = append(byName[j.Name.Get(l)], j)
	}
	hidden := map[int]bool{}
	for _, j := range s.opt.Catalog.Jobs {
		if j.EquipTier != "" && !listedTiers[j.EquipTier] && !j.Fourth && j.ID != current { // Fourth: 4th classes rAthena files as Normal (Spirit Handler)
			hidden[j.ID] = true
		}
	}
	for _, js := range byName {
		if len(js) < 2 {
			continue
		}
		hasUpper := false
		for _, j := range js {
			hasUpper = hasUpper || j.Upper
		}
		for _, j := range js {
			if hasUpper && !j.Upper && j.ID != current {
				hidden[j.ID] = true
			}
		}
	}
	return hidden
}
