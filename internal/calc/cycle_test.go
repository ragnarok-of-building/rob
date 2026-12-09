package calc

import "testing"

// The Mestre Celestial's cycle of the mockup: Explosão Galática (5 s
// cooldown), Firmamento (0,5 s fixed cast, 2 s cooldown), Colapso Estelar
// (0,495 s after-cast delay, 1 s cooldown) and Chute Meia-Lua (0,135 s cast,
// 0,7 s cooldown), at 0,52 s of attack motion.
func TestCycleClock(t *testing.T) {
	eg := Timing{CooldownMs: 5000, MotionMs: 520}
	fi := Timing{FixedMs: 500, CooldownMs: 2000, MotionMs: 520}
	co := Timing{AfterMs: 495, CooldownMs: 1000, MotionMs: 520}
	ch := Timing{CastMs: 135, CooldownMs: 700, MotionMs: 520}
	ts := []Timing{eg, fi, co, ch, co, ch}
	keys := []int{1, 2, 3, 4, 3, 4}
	steps, l := CycleClock(ts, keys)
	lap := l.Ms
	if lap != 5000 {
		t.Errorf("lap %v ms, want 5000 (Explosão Galática's cooldown)", lap)
	}
	// The motion runs during the cast: Firmamento (0,5 s) and Chute
	// Meia-Lua (0,135 s) take 0,52 s each, start to start, not cast + 0,52 s.
	want := []CycleStepTime{{1880, 0, 520}, {0, 500, 20}, {0, 0, 520}, {0, 135, 385}, {0, 0, 520}, {0, 135, 385}}
	for i, w := range want {
		if steps[i] != w {
			t.Errorf("step %d: %+v, want %+v", i+1, steps[i], w)
		}
	}
	sum := 0
	for _, s := range steps {
		sum += s.Ms()
	}
	if sum != 5000 {
		t.Errorf("steps add up to %d ms, want the lap", sum)
	}

	// From the start nothing waits: Explosão Galática lands at 0 and
	// Firmamento at 0,52 + 0,5 s.
	dmg := []float64{43921500, 20402640, 16376265, 12837646, 16376265, 12837646}
	if ms, n := CycleKill(ts, keys, dmg, 44256530, 1000); ms != 1020 || n != 2 {
		t.Errorf("kill at %d ms in %d uses, want 1020 ms in 2", ms, n)
	}
	if ms, n := CycleKill(ts, keys, dmg, 1e12, 100); ms != 0 || n != 0 {
		t.Errorf("past the limit: %d ms, %d uses, want 0, 0", ms, n)
	}

	// One skill alone goes at its own pace (AttackTiming's CycleMs).
	steps, l = CycleClock([]Timing{eg}, []int{1})
	lap = l.Ms
	if lap != 5000 || steps[0].WaitMs != 4480 {
		t.Errorf("Explosão Galática alone: lap %v, step %+v", lap, steps[0])
	}
	// The same skill twice waits its cooldown in between.
	_, l = CycleClock([]Timing{fi, fi}, []int{2, 2})
	lap = l.Ms
	if lap != 5000 {
		t.Errorf("Firmamento twice: lap %v, want 2 × (0,5 s + 2 s)", lap)
	}
	if s, lap := CycleClock(nil, nil); s != nil || lap.Ms != 0 {
		t.Errorf("empty cycle: %v, %v", s, lap)
	}
}

// One skill alone, as latam-ro-calc times it: max(cast + max(after-cast
// delay, cooldown), attack motion), the motion running during the cast; and
// the same pace from CycleClock.
func TestMotionDuringCast(t *testing.T) {
	for _, tc := range []struct {
		name string
		t    Timing
		want int
	}{
		{"cast longer than the motion", Timing{CastMs: 1000, AfterMs: 230, MotionMs: 740}, 1230},
		{"motion longer than cast + delay", Timing{CastMs: 300, AfterMs: 230, MotionMs: 740}, 740},
		{"no cast", Timing{AfterMs: 230, MotionMs: 740}, 740},
		{"cooldown", Timing{CastMs: 500, AfterMs: 300, CooldownMs: 2000, MotionMs: 740}, 2500},
		{"Earth Drive: no motion floor", Timing{AfterMs: 100, MotionMs: 520, NoMotionFloor: true}, 100},
	} {
		if _, lap := CycleClock([]Timing{tc.t}, []int{1}); lap.Ms != float64(tc.want) || !lap.Steady() {
			t.Errorf("%s: lap %v ms, want %d", tc.name, lap, tc.want)
		}
	}
}

// Laps that alternate: their mean over the pattern, flagged as not steady.
func TestLapOf(t *testing.T) {
	for _, tc := range []struct {
		lens []int
		want CycleLap
	}{
		{[]int{500, 500, 500, 500}, CycleLap{Ms: 500, Period: 1, MinMs: 500, MaxMs: 500}},
		{[]int{3100, 3500, 3100, 3500, 3100, 3500}, CycleLap{Ms: 3300, Period: 2, MinMs: 3100, MaxMs: 3500}},
		{[]int{1000, 1000, 1300, 1000, 1000, 1300}, CycleLap{Ms: 1100, Period: 3, MinMs: 1000, MaxMs: 1300}},
		{[]int{1000, 1100, 1200, 1400}, CycleLap{Ms: 1175, Period: 0, MinMs: 1000, MaxMs: 1400}},
	} {
		if l := lapOf(tc.lens); l != tc.want {
			t.Errorf("%v: %+v, want %+v", tc.lens, l, tc.want)
		}
	}
	if (CycleLap{Period: 2}).Steady() || !(CycleLap{Period: 1}).Steady() {
		t.Error("Steady")
	}
}
