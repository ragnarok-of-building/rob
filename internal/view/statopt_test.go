package view

import (
	"context"
	"math"
	"sort"
	"testing"

	"ragnarok-of-building/internal/calc"
)

// TestOptimizeStats: on random builds of the 4th classes (more with
// STRESS=n), each mode's columns stay within the points, the floors and the
// caps, keep the cast, ASPD and immunities asked for, and give applied what
// they say; the best never loses to the build and has no stat it could
// still raise with the points left.
func TestOptimizeStats(t *testing.T) {
	c, v := stressCatalog(t)
	builds := stressBuilds(t, c, v, stressN(2), 71)
	names := make([]string, 0, len(builds))
	for k := range builds {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		b := builds[k]
		calc.Normalize(&b, c)
		if c.Monster(b.Target) == nil {
			b.Target = 1002
		}
		// Some points left: the stats a little lower.
		for i := range b.Stats {
			b.Stats[i] = max(1, b.Stats[i]-7)
		}
		r0 := calc.Compute(b, c)
		total := r0.Points + spentOf(b.Stats)
		// Only the points left; all of them with DES locked as it is; and
		// also FOR locked at a number typed (which may cost damage).
		for mode := range 3 {
			all, for50 := mode > 0, mode == 2
			o := StatOptions{Goal: GoalDamage, All: all, KeepCast: true, KeepASPD: true, KeepImmune: true}
			if all {
				o.Locked[4] = true
			}
			if for50 {
				o.Locked[0], o.Min[0] = true, 50
			}
			res := v.OptimizeStats(context.Background(), b, o, "pt")
			if res.NoTarget || res.NoDamage || res.NoPoints || res.TooHigh {
				t.Logf("%s all=%v: nothing to compare", k, all)
				continue
			}
			if len(res.Cols) < 2 {
				t.Errorf("%s all=%v: no distribution beside the build", k, all)
				continue
			}
			base := v.s.baScore(b, GoalDamage)
			for _, cl := range res.Cols[1:] {
				if spentOf(cl.Stats) > total || cl.Left != total-spentOf(cl.Stats) {
					t.Errorf("%s all=%v %s: spends %d of %d, says %d left", k, all, cl.Title, spentOf(cl.Stats), total, cl.Left)
				}
				for i, x := range cl.Stats {
					lo := 1
					if !all {
						lo = b.Stats[i]
					}
					if x < lo || x > max(r0.MaxStat, b.Stats[i]) || (all && i == 4 && x != b.Stats[4]) || (for50 && i == 0 && x != 50) {
						t.Errorf("%s all=%v %s: stat %d = %d out of bounds", k, all, cl.Title, i, x)
					}
				}
				ap := v.ApplyStats(b, cl.Stats)
				got := v.s.baScore(ap, GoalDamage)
				if math.Abs(got/base-cl.Ratio) > 1e-9 {
					t.Errorf("%s all=%v %s: says %v, applied %v", k, all, cl.Title, cl.Ratio, got/base)
				}
				if all {
					r := calc.Compute(ap, c)
					if r.Cast().VarLeft > r0.Cast().VarLeft+1e-6 || r.ASPD < r0.ASPD {
						t.Errorf("%s %s: cast %.2f (was %.2f), ASPD %d (was %d)", k, cl.Title, r.Cast().VarLeft, r0.Cast().VarLeft, r.ASPD, r0.ASPD)
					}
					tol0 := r0.Tolerances()
					for j, x := range r.Tolerances() {
						if tol0[j].Pct >= 100 && x.Pct < 100 {
							t.Errorf("%s %s: loses the immunity to %s", k, cl.Title, x.Label)
						}
					}
				}
			}
			best := res.Cols[len(res.Cols)-1]
			if best.Ratio < 1-1e-9 && !for50 {
				t.Errorf("%s all=%v: the best loses to the build (%v)", k, all, best.Ratio)
			}
			for i, x := range best.Stats {
				free := !(all && i == 4) && !(for50 && i == 0) && x < max(r0.MaxStat, b.Stats[i])
				if free && calc.StatCost(x) <= best.Left {
					t.Errorf("%s all=%v: %d points left, and stat %d (%d) costs %d", k, all, best.Left, i, x, calc.StatCost(x))
				}
			}
			t.Logf("%s all=%v: %d tested, best %v %s (left %d)", k, all, res.Tested, best.Stats, best.Gain.Diff, best.Left)
		}
	}
}
