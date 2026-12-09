package calc

// A skill cycle: a fixed sequence of attacks (Build.Cycle) used over and
// over. Each step starts when the step before has released the next action
// and its own skill's cooldown has passed: the after-cast delay holds every
// skill, a cooldown only its own. It casts (variable + fixed) and lands; the
// next action waits for its after-cast delay, from the cast's end, and for
// the attack motion of the build's ASPD, from the step's start (the motion
// runs during the cast), as latam-ro-calc's rotation schedule does.

// CycleStepTime is one step of the cycle on the clock.
type CycleStepTime struct {
	WaitMs int // waiting for the skill's own cooldown
	CastMs int // variable + fixed cast
	// DelayMs: from the cast's end to the next action, the after-cast
	// delay or what is left of the attack motion, the longer.
	DelayMs int
}

// Ms is the time the step takes.
func (s CycleStepTime) Ms() int { return s.WaitMs + s.CastMs + s.DelayMs }

// cycleLaps is how many laps CycleClock runs before it reads one: by then
// the cooldowns left over from one lap into the next have settled.
const cycleLaps = 48

// CycleClock times a cycle: ts are its steps' timings, in order, and keys
// the skill each one is (a cooldown holds the steps of the same skill). It
// gives the steps of a lap once the cycle has been running a while (the
// cooldown a lap leaves weighs on the next) and the lap's length, the mean
// of the last laps (ms). An empty cycle gives nothing.
func CycleClock(ts []Timing, keys []int) ([]CycleStepTime, float64) {
	if len(ts) == 0 {
		return nil, 0
	}
	var steps []CycleStepTime
	var starts []int
	c := newCycleRun(ts, keys)
	for lap := 0; lap < cycleLaps; lap++ {
		starts = append(starts, c.ready)
		steps = steps[:0]
		for i := range ts {
			st, _ := c.step(i)
			steps = append(steps, st)
		}
	}
	const mean = cycleLaps / 2
	lapMs := float64(c.ready-starts[cycleLaps-mean]) / mean
	return steps, lapMs
}

// CycleKill runs the cycle from the start (nothing on cooldown) until the
// damage, dmg per step, reaches hp: when the last use lands (ms) and how
// many uses it took. 0, 0 when it never does within limit uses.
func CycleKill(ts []Timing, keys []int, dmg []float64, hp, limit int) (int, int) {
	if len(ts) == 0 || hp <= 0 {
		return 0, 0
	}
	c := newCycleRun(ts, keys)
	sum := 0.0
	for n := 1; n <= limit; n++ {
		i := (n - 1) % len(ts)
		_, landed := c.step(i)
		sum += dmg[i]
		if sum >= float64(hp) {
			return landed, n
		}
	}
	return 0, 0
}

type cycleRun struct {
	ts    []Timing
	keys  []int
	ready int         // when the after-cast delay and the motion end
	cd    map[int]int // when each skill's cooldown ends
}

func newCycleRun(ts []Timing, keys []int) *cycleRun {
	return &cycleRun{ts: ts, keys: keys, cd: map[int]int{}}
}

// step uses step i: its times and when it lands.
func (c *cycleRun) step(i int) (CycleStepTime, int) {
	t := c.ts[i]
	start := max(c.ready, c.cd[c.keys[i]])
	st := CycleStepTime{WaitMs: start - c.ready, CastMs: t.CastMs + t.FixedMs}
	landed := start + st.CastMs
	// The after-cast delay runs from the cast's end; the motion is a floor
	// from this step's start to the next, so it runs during the cast.
	c.ready = max(landed+t.AfterMs, start+t.motionFloor())
	st.DelayMs = c.ready - landed
	c.cd[c.keys[i]] = landed + t.CooldownMs
	return st, landed
}
