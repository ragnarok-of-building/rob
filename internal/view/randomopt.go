package view

import (
	"slices"
	"sort"

	"ragnarok-of-building/internal/gamedata"
)

// randomOptList is the random options an item can still take besides the
// ones it has (have, their IDs), sorted by name, with their value range
// when the item's options are known: those of every position left free,
// so a second-line option shows before the first line is set. Every
// option otherwise.
func randomOptList(c *gamedata.Catalog, item int, have []int, l string) []optLine {
	var list []optLine
	if spec := c.ItemOpts[item]; spec != nil && len(spec.Positions) > 0 {
		seen := map[int]bool{}
		for _, rolls := range spec.Positions {
			for _, r := range rolls {
				o := c.RandomOpts[r.ID]
				if o == nil || seen[r.ID] {
					continue
				}
				seen[r.ID] = true
				pos := spec.Assign(append(slices.Clone(have), r.ID))
				if p := pos[len(pos)-1]; p >= 0 && !slices.Contains(pos, -1) {
					for _, a := range spec.At(p) {
						if a.ID == r.ID {
							list = append(list, optLine{ID: a.ID, Min: a.Min, Max: a.Max, Label: o.Label(l, 0)})
						}
					}
				}
			}
		}
	} else {
		for id, o := range c.RandomOpts {
			list = append(list, optLine{ID: id, Label: o.Label(l, 0)})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Label != list[j].Label {
			return list[i].Label < list[j].Label
		}
		return list[i].ID < list[j].ID
	})
	return list
}
