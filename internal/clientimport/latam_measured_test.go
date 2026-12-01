package clientimport

import (
	"testing"

	"ragnarok-of-building/internal/gamedata"
)

// TestNightWatchBase: the curve goes through the bases the Guerrilheiro
// replays imply.
func TestNightWatchBase(t *testing.T) {
	j := &gamedata.Job{Code: "JT_NIGHT_WATCH"}
	if !applyMeasuredBase(j) {
		t.Fatal("no curve")
	}
	for _, m := range []struct{ lv, hp, sp int }{
		{201, 24672, 1398}, {202, 24858, 1418}, {212, 26759, 1636}, {217, 27742, 1756},
		{222, 28743, 1884}, {223, 28946, 1908}, {227, 29766, 2017},
	} {
		hp, sp := j.BaseHP[m.lv-1], j.BaseSP[m.lv-1]
		if d := hp - m.hp; d < -1 || d > 1 {
			t.Errorf("HP %d: %d, measured %d", m.lv, hp, m.hp)
		}
		if d := sp - m.sp; d < -2 || d > 2 {
			t.Errorf("SP %d: %d, measured %d", m.lv, sp, m.sp)
		}
	}
}
