package sim

import "time"

// Result is what a run produces.
type Result struct {
	Counts  []Counts      // totals at step 0, 1, ..., Steps
	Final   []Agent       // the population after the last step
	Elapsed time.Duration // time spent on the steps, not the setup
}

// Observer is called with the population at step 0 and after every
// step, for example to draw a frame. It must not change the agents.
// Pass nil when timing a run, so that drawing is not timed.
type Observer func(step int, agents []Agent)

// RunSerial runs the simulation on one goroutine, using the grid to
// find nearby agents. It is the fastest serial version, so it is the
// baseline for absolute speed-up.
func RunSerial(s Settings, observe Observer) Result {
	return runSerial(s, true, observe)
}

// RunNaive runs the simulation on one goroutine, checking every pair
// of agents. It is used to check that the grid gives the same answer.
func RunNaive(s Settings, observe Observer) Result {
	return runSerial(s, false, observe)
}

// runSerial is RunSerial with or without the grid.
//
// Each step: move everyone into next, find who is near whom, update
// health from cur into next, then swap cur and next.
func runSerial(s Settings, useGrid bool, observe Observer) Result {
	cur := NewPopulation(s)
	next := make([]Agent, len(cur))
	grid := newGrid(&s)
	r2 := s.Radius * s.Radius

	counts := make([]Counts, 0, s.Steps+1)
	counts = append(counts, CountAgents(cur))

	if observe != nil {
		observe(0, cur)
	}

	start := time.Now()

	for step := 1; step <= s.Steps; step++ {
		t := uint64(step)

		for i := range cur {
			moveAgent(&s, cur, next, i, t)
		}

		if useGrid {
			grid.build(cur, next)
		}

		for i := range cur {
			near := 0

			if cur[i].Status == Susceptible {
				if useGrid {
					near = grid.infectedNear(next, i, r2)
				} else {
					near = infectedNearAll(cur, next, i, r2)
				}
			}

			updateHealth(&s, cur, next, i, t, near)
		}

		cur, next = next, cur
		counts = append(counts, CountAgents(cur))

		if observe != nil {
			observe(step, cur)
		}
	}

	return Result{Counts: counts, Final: cur, Elapsed: time.Since(start)}
}
