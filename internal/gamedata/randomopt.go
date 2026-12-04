package gamedata

import (
	"slices"
	"strconv"
	"strings"
)

// RandomOpt is a random option ("bônus aleatório"): the client's text for it
// (a format with %d for the value) and the rAthena script that applies it.
type RandomOpt struct {
	ID     int    `json:"id"`
	Var    string `json:"var,omitempty"` // VAR_MAXHPAMOUNT...
	Name   Text   `json:"name,omitempty"`
	Script string `json:"script"`
}

// OptRange is a random option a position can roll, with its value range.
type OptRange struct {
	ID  int `json:"id"`
	Min int `json:"min,omitempty"`
	Max int `json:"max,omitempty"`
}

// ItemOpts says which random options an item can get. Positions lists, in
// order, the options each position can roll (from rAthena's groups). When
// only a count is known (latam-ro-calc), Any is that count and any option
// goes.
type ItemOpts struct {
	Positions [][]OptRange `json:"pos,omitempty"`
	Any       int          `json:"any,omitempty"`
}

// Slots is how many random options the item takes.
func (o *ItemOpts) Slots() int {
	if o == nil {
		return 0
	}
	return max(len(o.Positions), o.Any)
}

// At lists the options position i can roll; nil means any option.
func (o *ItemOpts) At(i int) []OptRange {
	if o == nil || i >= len(o.Positions) {
		return nil
	}
	return o.Positions[i]
}

// Assign puts each option (ids, in the item's order) on a position that
// rolls it, so a later position's option (P.ATQ on the second line of a
// shadow piece) can be set before the first line has one. pos[i] is the
// position of ids[i], -1 when no free position rolls it. Options keep the
// earliest positions they can. With no per-position lists (only a count),
// option i is at position i.
func (o *ItemOpts) Assign(ids []int) []int {
	pos := make([]int, len(ids))
	if o == nil || len(o.Positions) == 0 {
		for i := range pos {
			pos[i] = -1
			if i < o.Slots() {
				pos[i] = i
			}
		}
		return pos
	}
	rolls := func(p, id int) bool {
		for _, r := range o.Positions[p] {
			if r.ID == id {
				return true
			}
		}
		return false
	}
	owner := make([]int, len(o.Positions)) // position -> option index + 1
	var try func(i int, seen []bool) bool
	try = func(i int, seen []bool) bool { // augmenting path (bipartite matching)
		for p := range o.Positions {
			if seen[p] || !rolls(p, ids[i]) {
				continue
			}
			seen[p] = true
			if owner[p] == 0 || try(owner[p]-1, seen) {
				owner[p] = i + 1
				return true
			}
		}
		return false
	}
	for i := range ids {
		try(i, make([]bool, len(o.Positions)))
	}
	for i := range pos {
		pos[i] = -1
	}
	for p, w := range owner {
		if w > 0 {
			pos[w-1] = p
		}
	}
	return pos
}

// Order sorts an item's options ({id, value}) by the position each sits
// in (see Assign), the ones no position takes last.
func (o *ItemOpts) Order(opts [][2]int) {
	ids := make([]int, len(opts))
	for i, op := range opts {
		ids[i] = op[0]
	}
	pos := o.Assign(ids)
	idx := make([]int, len(opts))
	for i := range idx {
		idx[i] = i
	}
	key := func(i int) int {
		if pos[i] < 0 {
			return 1 << 20
		}
		return pos[i]
	}
	slices.SortStableFunc(idx, func(a, b int) int { return key(a) - key(b) })
	sorted := make([][2]int, len(opts))
	for i, k := range idx {
		sorted[i] = opts[k]
	}
	copy(opts, sorted)
}

// Label is the option's text in a language with the value filled in
// ("MaxHP +100"); with v = 0 the value shows as N ("MaxHP +N").
func (o *RandomOpt) Label(lang string, v int) string {
	name := o.Name.Get(lang)
	if name == "" {
		name = o.Var
	}
	val := "N"
	if v != 0 {
		val = strconv.Itoa(v)
	}
	name = strings.ReplaceAll(name, "%%", "%")
	return strings.TrimSpace(strings.Replace(name, "%d", val, 1))
}
