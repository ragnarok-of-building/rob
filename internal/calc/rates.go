package calc

import (
	"strings"

	"ragnarok-of-building/internal/gamedata"
)

// Rates are the build's EXP and drop bonuses in %: the gear's (bExpAddRace,
// bExpAddClass, bDropAddRace) and the rate items' (manuals, gums, VIP).
// Against m they count its race and class too; without one, only those
// against every race and class.
func Rates(r Result, m *gamedata.Monster) (exp, drop int) {
	race, class := []string{"RC_All"}, []string{"Class_All"}
	if m != nil {
		race, class = append(race, "RC_"+m.Race), append(class, "Class_"+m.Class)
	}
	exp = sumExtra(r.Extra, "bExpAddRace", race...) + sumExtra(r.Extra, "bExpAddClass", class...)
	drop = sumExtra(r.Extra, "bDropAddRace", race...)
	return exp, drop
}

// sumExtra adds the bonus2 name's values whose first argument is one of
// args (case ignored).
func sumExtra(extra map[string]int, name string, args ...string) int {
	n, prefix := 0, name+" "
	for k, v := range extra {
		rest, ok := strings.CutPrefix(k, prefix)
		if !ok {
			continue
		}
		arg, _, _ := strings.Cut(strings.TrimLeft(rest, " "), " ")
		for _, want := range args {
			if strings.EqualFold(strings.Trim(arg, `"`), want) {
				n += v
				break
			}
		}
	}
	return n
}
