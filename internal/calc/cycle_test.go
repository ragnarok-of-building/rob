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
	steps, lap := CycleClock(ts, keys)
	if lap != 5000 {
		t.Errorf("lap %v ms, want 5000 (Explosão Galática's cooldown)", lap)
	}
	want := []CycleStepTime{{1110, 0, 520}, {0, 500, 520}, {0, 0, 520}, {0, 135, 520}, {0, 0, 520}, {0, 135, 520}}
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
	steps, lap = CycleClock([]Timing{eg}, []int{1})
	if lap != 5000 || steps[0].WaitMs != 4480 {
		t.Errorf("Explosão Galática alone: lap %v, step %+v", lap, steps[0])
	}
	// The same skill twice waits its cooldown in between.
	_, lap = CycleClock([]Timing{fi, fi}, []int{2, 2})
	if lap != 5000 {
		t.Errorf("Firmamento twice: lap %v, want 2 × (0,5 s + 2 s)", lap)
	}
	if s, lap := CycleClock(nil, nil); s != nil || lap != 0 {
		t.Errorf("empty cycle: %v, %v", s, lap)
	}
}
