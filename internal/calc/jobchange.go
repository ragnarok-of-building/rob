package calc

import (
	"slices"

	"ragnarok-of-building/internal/gamedata"
)

// Switching class in the class list takes off what the new class cannot
// wear. Normalize only warns about it (replays show LATAM gear rAthena
// forbids), so this runs only when the player picks the class.

// UsableBy reports whether a class can use an item: rAthena's class rules
// (Job.CanEquip) and, for ammunition, which has none, a weapon of the
// class that fires it or a skill of its tree that throws it.
func UsableBy(c *gamedata.Catalog, j *gamedata.Job, it *gamedata.Item) bool {
	if j == nil || it == nil {
		return true
	}
	if !j.CanEquip(it) {
		return false
	}
	if it.Type != "Ammo" {
		return true
	}
	weapons, known := ammoWeapons[it.SubType]
	for _, w := range weapons {
		if _, ok := j.BaseASPD[w]; ok {
			return true
		}
	}
	thrown := false
	for code, sub := range ammoSkills {
		if sub != it.SubType {
			continue
		}
		thrown = true
		if slices.ContainsFunc(ChainSkills(c, j.ID), func(s *gamedata.Skill) bool { return s.Code == code }) {
			return true
		}
	}
	// An ammunition no weapon or skill here is known to use stays.
	return !known && !thrown
}

// ChangeJob puts the build on another class: its skills and traits start
// over and the equipment the class cannot use comes off. It returns the
// names (in language l) of what came off, in slot order.
func ChangeJob(b *Build, c *gamedata.Catalog, job int, l string) (removed []string) {
	b.Job = job
	b.Skills = nil
	b.Traits = [6]int{}
	j := c.Jobs[job]
	for _, slot := range Slots {
		e, ok := b.Equip[slot]
		if !ok {
			continue
		}
		if it := c.Items[e.Item]; it != nil && !UsableBy(c, j, it) {
			delete(b.Equip, slot)
			if name := it.Name.Get(l); !slices.Contains(removed, name) { // a headgear on two slots
				removed = append(removed, name)
			}
		}
	}
	return removed
}
