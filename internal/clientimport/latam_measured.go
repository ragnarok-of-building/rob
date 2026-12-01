package clientimport

import (
	"math"

	"ragnarok-of-building/internal/gamedata"
)

// measuredBase are base HP/SP curves read from the game, for classes whose
// rows in latam-ro-calc are placeholders. Each is a quadratic in
// x = level − 200 that goes through the base the recordings imply (MaxHP and
// MaxSP of the status container, with the worn gear, its event bonuses and
// the character's VIT/INT taken back out), to within one point.
//
// Night Watch (latam-ro-calc used rAthena's formula with guessed factors:
// HP 0,2% over, SP 15-33% over). Bases from 15 Guerrilheiro replays:
//
//	level   201    202    212    217    222    223    227
//	HP    24672  24858  26759  27742  28743  28946  29766
//	SP     1398   1418   1636   1756   1884   1908   2017
var measuredBase = map[string]struct{ hp, sp [3]float64 }{
	"JT_NIGHT_WATCH": {hp: [3]float64{24487.18, 184.423, 0.4103}, sp: [3]float64{1377.97, 19.7208, 0.1465}},
}

// applyMeasuredBase puts the measured curves over levels 200-250.
func applyMeasuredBase(j *gamedata.Job) bool {
	m, ok := measuredBase[j.Code]
	if !ok {
		return false
	}
	at := func(p [3]float64, lv int) int {
		x := float64(lv - 200)
		return int(math.Round(p[0] + p[1]*x + p[2]*x*x))
	}
	for lv := 200; lv <= 250; lv++ {
		for len(j.BaseHP) < lv {
			j.BaseHP = append(j.BaseHP, 0)
		}
		for len(j.BaseSP) < lv {
			j.BaseSP = append(j.BaseSP, 0)
		}
		j.BaseHP[lv-1], j.BaseSP[lv-1] = at(m.hp, lv), at(m.sp, lv)
	}
	return true
}
