package view

import (
	"path/filepath"
	"slices"
	"testing"

	"ragnarok-of-building/internal/calc"
	"ragnarok-of-building/internal/gamedata"
)

// A shadow piece with the Caderno's two lines offers P.ATQ (second line)
// before the first line has a BA, and keeps it on the second line.
func TestShadowOptsAnyLine(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	const pod, patq, hit = 24751, 249, 18 // Manopla Sombria POD, P.ATQ, Precisão
	ids := func(l []optLine) (out []int) {
		for _, o := range l {
			out = append(out, o.ID)
		}
		return out
	}
	if l := ids(randomOptList(c, pod, nil, "pt")); !slices.Contains(l, patq) || !slices.Contains(l, hit) {
		t.Fatalf("empty item: P.ATQ and Precisão both offered, got %v", l)
	}
	// With P.ATQ set, the second line is taken: only first-line options.
	if l := ids(randomOptList(c, pod, []int{patq}, "pt")); slices.Contains(l, patq) || slices.Contains(l, 243) || !slices.Contains(l, hit) {
		t.Fatalf("with P.ATQ: %v", l)
	}
	if l := randomOptList(c, pod, []int{patq, hit}, "pt"); len(l) != 0 {
		t.Fatalf("both lines taken: %v", l)
	}
	spec := c.ItemOpts[pod]
	opts := [][2]int{{patq, 2}, {hit, 9}}
	spec.Order(opts)
	if opts[0][0] != hit || opts[1][0] != patq {
		t.Fatalf("Order: %v, want Precisão then P.ATQ", opts)
	}
	// The editor shows P.ATQ's range even alone on the item.
	v, _ := New(Options{Catalog: c})
	b := v.NewBuild(4302)
	b.Equip = map[string]calc.Equip{}
	b.Equip[calc.ShWeapon] = calc.Equip{Item: pod, Opts: [][2]int{{patq, 2}}}
	for _, sv := range v.s.buildView(b, "pt").Slots {
		if sv.Key == calc.ShWeapon && (len(sv.Opts) != 1 || sv.Opts[0].Max != 2) {
			t.Fatalf("P.ATQ line: %+v", sv.Opts)
		}
	}
}

// Browsing a slot lists the newest items first: the Manopla Sombria
// Magistral is in the shadow weapon list without a search.
func TestPickNewestFirst(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	v, _ := New(Options{Catalog: c})
	b := v.NewBuild(4302)
	items, _ := v.PickItems(b, calc.ShWeapon, false, -1, "", "pt")
	if !slices.ContainsFunc(items, func(it ItemView) bool { return it.ID == 24792 }) {
		t.Fatalf("Manopla Sombria Magistral not in the first %d", len(items))
	}
}

// The expanded 4th classes (Shinkiro, Shiranui, Guerrilheiro) wear the
// "Classes 4" items: the Manopla Sombria Magistral shows in their search.
func TestExpandedFourthMasterShadow(t *testing.T) {
	c, err := gamedata.Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("catalog not generated")
	}
	v, _ := New(Options{Catalog: c})
	for _, job := range []int{4304, 4305, 4306} {
		items, _ := v.PickItems(v.NewBuild(job), calc.ShWeapon, false, -1, "magistral", "pt")
		if !slices.ContainsFunc(items, func(it ItemView) bool { return it.ID == 24792 }) {
			t.Errorf("job %d: Manopla Sombria Magistral not offered", job)
		}
	}
}
