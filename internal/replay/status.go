package replay

import (
	"encoding/binary"
	"maps"
	"sort"
)

// activeStatuses follows the character's statuses through the recording:
// the ones up at the start (EfstList chunks: ID u32 @0, val1 u32 @8), then
// 0x0983/0x043f/0x0196 status changes (index u16 @2, ID u32 @4, on u8 @8;
// 0x0983 also val1 u32 @17). It returns the set as it was at the
// character's biggest hit on a monster, the moment a damage check compares
// against, or at the end when it hit nothing, and the values of the
// statuses in valued and of Params.
//
// The Mira Focalizada count (EfstAimCount) is spent by the skill: the
// client gets it back to 0 just before the hits, which were dealt with the
// count it had, so a hit takes the count from before that reset.
func activeStatuses(aid uint32, start []chunk, initial, stream [][]byte) ([]int, map[int]int, map[int]int) {
	params := map[int]int{}
	var atParams map[int]int
	on := map[int]bool{}
	val := map[int]int{}
	spent := map[int]int{} // count reset by the cast: the value it had
	for _, c := range start {
		if len(c.data) < 4 {
			continue
		}
		id := int(binary.LittleEndian.Uint32(c.data))
		on[id] = true
		if valued[id] && len(c.data) >= 12 {
			val[id] = int(int32(binary.LittleEndian.Uint32(c.data[8:])))
		}
	}
	mobs := map[uint32]bool{}
	var best int64 = -1
	var at map[int]bool
	var atVal map[int]int
	snap := func() map[int]bool {
		m := make(map[int]bool, len(on))
		for k, v := range on {
			if v {
				m[k] = true
			}
		}
		return m
	}
	snapVal := func() map[int]int {
		m := map[int]int{}
		for k, v := range val {
			if on[k] {
				m[k] = v
			}
		}
		for k, v := range spent {
			m[k], at[k] = v, true
		}
		return m
	}
	handle := func(p []byte) {
		if len(p) < 2 {
			return
		}
		if id, e, ok := readEntity(p); ok {
			mobs[id] = e.kind == objMonster
			return
		}
		u32 := func(o int) uint32 { return binary.LittleEndian.Uint32(p[o:]) }
		switch binary.LittleEndian.Uint16(p) {
		case 0x0983, 0x043f, 0x0196:
			if len(p) >= 9 && u32(4) == aid {
				id := int(binary.LittleEndian.Uint16(p[2:]))
				v := 0
				if p[8] != 0 && binary.LittleEndian.Uint16(p) == 0x0983 && len(p) >= 21 {
					v = int(int32(u32(17)))
				}
				if valued[id] {
					if p[8] != 0 && v == 0 && on[id] && val[id] > 0 {
						spent[id] = val[id]
					} else if v > 0 {
						delete(spent, id)
					}
					val[id] = v
				}
				on[id] = p[8] != 0
			}
		case 0x00b0:
			if len(p) >= 8 {
				switch id := int(binary.LittleEndian.Uint16(p[2:])); id {
				case ParamHIT, ParamPATK, ParamSMATK:
					params[id] = int(int32(u32(4)))
				}
			}
		case 0x01de, 0x08c8, 0x02e1:
			src, dst, at0 := 0, 0, 0
			switch binary.LittleEndian.Uint16(p) {
			case 0x01de:
				if len(p) < 33 {
					return
				}
				src, dst, at0 = 4, 8, 24
			default:
				if len(p) < 33 {
					return
				}
				src, dst, at0 = 2, 6, 22
			}
			if u32(src) != aid || !mobs[u32(dst)] {
				return
			}
			if d := int64(int32(u32(at0))); d > best {
				best, at = d, snap()
				atVal = snapVal()
				atParams = maps.Clone(params)
			}
		}
	}
	for _, p := range initial {
		handle(p)
	}
	for _, p := range stream {
		handle(p)
	}
	if at == nil {
		at = snap()
		atVal = snapVal()
		atParams = params
	}
	out := make([]int, 0, len(at))
	for id := range at {
		out = append(out, id)
	}
	sort.Ints(out)
	return out, atVal, atParams
}

// The character's own values (0x00b0) activeStatuses keeps.
const (
	ParamHIT   = 49
	ParamPATK  = 225
	ParamSMATK = 226
)

// valued are the statuses whose value activeStatuses keeps.
var valued = map[int]bool{EfstAimCount: true}
