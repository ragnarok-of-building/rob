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

// cycleLaps is how many laps CycleClock runs: the first half lets the
// cooldowns left over from one lap into the next settle, the second is
// read.
const cycleLaps = 48

// CycleLap is how long a lap of a cycle takes once it has been running.
// When a cooldown does not fit the lap evenly the laps alternate (3,1 s,
// 3,5 s, 3,1 s...): Ms is then their mean, Period how many laps the
// pattern takes to repeat, and MinMs and MaxMs the shortest and longest
// lap. Period 0: no pattern within half the laps read, Ms is the mean of
// those laps; either way, an estimate (latam-ro-calc's super-cycle).
type CycleLap struct {
	Ms           float64
	Period       int
	MinMs, MaxMs int
}

// Steady: every lap takes the same time.
func (l CycleLap) Steady() bool { return l.Period == 1 }

// CycleClock times a cycle: ts are its steps' timings, in order, and keys
// the skill each one is (a cooldown holds the steps of the same skill). It
// gives the steps of a lap once the cycle has been running a while (the
// cooldown a lap leaves weighs on the next) and the laps' length. An empty
// cycle gives nothing.
func CycleClock(ts []Timing, keys []int) ([]CycleStepTime, CycleLap) {
	if len(ts) == 0 {
		return nil, CycleLap{}
	}
	var steps []CycleStepTime
	var lens []int // the laps read
	c := newCycleRun(ts, keys)
	for lap := 0; lap < cycleLaps; lap++ {
		start := c.ready
		steps = steps[:0]
		for i := range ts {
			st, _ := c.step(i)
			steps = append(steps, st)
		}
		if lap >= cycleLaps/2 {
			lens = append(lens, c.ready-start)
		}
	}
	return steps, lapOf(lens)
}

// lapOf reads the laps' lengths: the shortest pattern they repeat and its
// mean, or the mean of them all when none repeats.
func lapOf(lens []int) CycleLap {
	l := CycleLap{MinMs: lens[0], MaxMs: lens[0]}
	for _, n := range lens {
		l.MinMs, l.MaxMs = min(l.MinMs, n), max(l.MaxMs, n)
	}
	mean := func(xs []int) float64 {
		sum := 0
		for _, x := range xs {
			sum += x
		}
		return float64(sum) / float64(len(xs))
	}
next:
	for p := 1; p <= len(lens)/2; p++ {
		for i := p; i < len(lens); i++ {
			if lens[i] != lens[i-p] {
				continue next
			}
		}
		l.Period, l.Ms = p, mean(lens[len(lens)-p:])
		return l
	}
	l.Ms = mean(lens)
	return l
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
