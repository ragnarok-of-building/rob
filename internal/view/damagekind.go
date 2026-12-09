package view

import "ragnarok-of-building/internal/calc"

// damageKind says what the build's damage is: physical, magic or both.
// It is the main attack's, or with a cycle every step's. A basic attack and
// a skill without a magic formula are physical.
type damageKind struct{ phys, magic bool }

func (s *Server) damageKind(b calc.Build) damageKind {
	c := s.opt.Catalog
	var k damageKind
	add := func(id, variant int) {
		sk := c.Skills[id]
		if id == 0 || sk == nil {
			k.phys = true
			return
		}
		f := calc.FormulaFor(c, b.Phase, b.Job, sk.Code)
		if vs := f.Variants(); len(vs) > 1 {
			f = f.Pick(min(max(variant, 0), len(vs)-1))
		}
		if f != nil && f.Magic {
			k.magic = true
		} else {
			k.phys = true
		}
	}
	if s.cycleGoal(b, GoalDamage) {
		for _, id := range b.Cycle {
			add(id, 0)
		}
	} else {
		add(b.Atk.Skill, b.Atk.Variant)
	}
	return k
}

// shows says whether a row about one kind of damage ("phys", "magic"; ""
// for any) is worth showing: the build's damage is of that kind.
func (k damageKind) shows(kind string) bool {
	switch {
	case kind == "" || (!k.phys && !k.magic):
		return true
	case kind == "phys":
		return k.phys
	}
	return k.magic
}
