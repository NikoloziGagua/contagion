// The parallel version: the same simulation split between several
// worker goroutines that meet at barriers between the parts of a step.

package sim

import (
	"sync"
	"sync/atomic"
	"time"
)

// slot holds one worker's totals, padded to a 64-byte cache line so
// that workers saving their totals at the same time do not slow each
// other down (false sharing). Counts is 3 ints, 24 bytes, so 40 bytes
// of padding fill the rest of the line.
type slot struct {
	Counts
	_ [64 - 24]byte
}

// RunParallel runs the simulation on several goroutines (workers).
//
// It applies the same rules as RunSerial, in the same order, so it
// gives exactly the same result. What changes is who does the work:
// each worker owns a fixed block of agents and a fixed block of grid
// cells, and writes only to those. Between phases every worker waits
// at a barrier, so no phase reads data that another is still writing.
//
// With serialGrid set, worker 0 builds the grid alone while the others
// wait. That is slower, and is there to measure the effect of leaving
// part of a step serial (Amdahl's law).
func RunParallel(s Settings, workers int, serialGrid bool, observe Observer) Result {
	workers = max(workers, 1)

	cur := NewPopulation(s)
	next := make([]Agent, len(cur))
	grid := newGrid(&s)
	r2 := s.Radius * s.Radius

	agents := len(cur)
	cells := len(grid.count)
	barrier := NewBarrier(workers)
	blockSums := make([]int32, workers) // infected agents in each worker's cells
	totals := make([]slot, workers)     // each worker's S, I, R for the step

	counts := make([]Counts, 0, s.Steps+1)
	counts = append(counts, CountAgents(cur))

	if observe != nil {
		observe(0, cur)
	}

	start := time.Now()

	// one worker's whole run. Worker w always handles the same block of
	// agents (lo to hi) and the same block of grid cells, for every step.
	work := func(w int) {
		lo, hi := share(agents, workers, w)
		cellLo, cellHi := share(cells, workers, w)

		for step := 1; step <= s.Steps; step++ {
			t := uint64(step)

			// phase 1: move my agents, empty my cells
			for i := lo; i < hi; i++ {
				moveAgent(&s, cur, next, i, t)
			}

			clear(grid.count[cellLo:cellHi])
			barrier.Wait()

			// the Amdahl's law experiment: worker 0 builds the whole grid
			// on its own while everyone else waits at the barrier
			if serialGrid {
				if w == 0 {
					grid.build(cur, next)
				}

				barrier.Wait()
			} else {
				// phase 2: find my infected agents' cells and count them.
				// Two workers can have agents in the same cell, so the
				// count goes up with an atomic add that can't lose one.
				for i := lo; i < hi; i++ {
					if cur[i].Status == Infected {
						c := grid.cellOf(next[i].X, next[i].Y)
						grid.cell[i] = int32(c)
						atomic.AddInt32(&grid.count[c], 1)
					}
				}

				barrier.Wait()

				// phase 3: total the agents in my cells
				var sum int32
				for _, n := range grid.count[cellLo:cellHi] {
					sum += n
				}

				blockSums[w] = sum
				barrier.Wait()

				// phase 4: work out where each of my cells starts. My
				// cells come after the cells of every worker before me.
				var base int32
				for _, n := range blockSums[:w] {
					base += n
				}

				for c := cellLo; c < cellHi; c++ {
					grid.start[c] = base
					grid.cursor[c] = base
					base += grid.count[c]
				}

				if w == workers-1 {
					grid.start[cells] = base
				}

				barrier.Wait()

				// phase 5: place my infected agents in their cells. The
				// atomic add hands every agent its own place, even when
				// two workers fill the same cell at once.
				for i := lo; i < hi; i++ {
					if cur[i].Status == Infected {
						place := atomic.AddInt32(&grid.cursor[grid.cell[i]], 1) - 1
						grid.order[place] = int32(i)
					}
				}

				barrier.Wait()
			}

			// phase 6: update my agents' health and count them
			var mine Counts

			for i := lo; i < hi; i++ {
				near := 0

				if cur[i].Status == Susceptible {
					near = grid.infectedNear(next, i, r2)
				}

				updateHealth(&s, cur, next, i, t, near)
				mine.add(next[i].Status)
			}

			totals[w].Counts = mine
			barrier.Wait()

			// phase 7: worker 0 alone swaps and records the step
			if w == 0 {
				cur, next = next, cur

				var all Counts
				for k := range totals {
					all.S += totals[k].S
					all.I += totals[k].I
					all.R += totals[k].R
				}

				counts = append(counts, all)

				if observe != nil {
					observe(step, cur)
				}
			}

			barrier.Wait()
		}
	}

	// start one goroutine per worker, then wait until all of them have
	// finished every step
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			work(w)
		}()
	}

	wg.Wait()

	return Result{Counts: counts, Final: cur, Elapsed: time.Since(start)}
}

// share splits n items into parts nearly equal blocks and returns block
// k as the range lo up to (not including) hi. Blocks differ in size by
// at most one, and each block's hi is the next block's lo.
func share(n, parts, k int) (lo, hi int) {
	return k * n / parts, (k + 1) * n / parts
}
