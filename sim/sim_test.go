// Tests that the three versions agree, that the model behaves sensibly,
// and that the barrier really holds everyone back. Run with:
//
//	go test ./sim
//	go test -race ./sim

package sim

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

// small returns settings that run quickly in tests.
func small(seed uint64) Settings {
	s := Defaults()
	s.Agents = 800
	s.WorldSize = DensityWorld(s.Agents)
	s.Steps = 150
	s.Seed = seed

	return s
}

// same reports whether two runs gave identical results.
func same(a, b Result) bool {
	return slices.Equal(a.Counts, b.Counts) &&
		Fingerprint(a.Final) == Fingerprint(b.Final)
}

// The grid must find exactly the same neighbours as checking everyone.
func TestGridMatchesEveryPair(t *testing.T) {
	for seed := uint64(1); seed <= 5; seed++ {
		s := small(seed)

		if !same(RunNaive(s, nil), RunSerial(s, nil)) {
			t.Fatalf("seed %d: grid and all-pairs runs differ", seed)
		}
	}
}

// Every worker count, with and without the serial grid, must give the
// same result as the serial version.
func TestParallelMatchesSerial(t *testing.T) {
	for seed := uint64(1); seed <= 3; seed++ {
		s := small(seed)
		want := RunSerial(s, nil)

		for _, workers := range []int{1, 2, 3, 4, 7, 8, 16} {
			for _, serialGrid := range []bool{false, true} {
				got := RunParallel(s, workers, serialGrid, nil)

				if !same(want, got) {
					t.Fatalf("seed %d, %d workers, serial grid %v: differs from serial",
						seed, workers, serialGrid)
				}
			}
		}
	}
}

// Some workers get no agents at all here, and it must still work.
func TestMoreWorkersThanAgents(t *testing.T) {
	s := small(1)
	s.Agents = 5
	s.StartIll = 1

	if !same(RunSerial(s, nil), RunParallel(s, 16, false, nil)) {
		t.Fatal("16 workers on 5 agents differs from serial")
	}
}

// The same seed must always give the same run.
func TestRunIsRepeatable(t *testing.T) {
	s := small(4)

	if !same(RunSerial(s, nil), RunSerial(s, nil)) {
		t.Fatal("two runs with the same seed differ")
	}
}

// Nobody goes missing: S + I + R is the whole population at every step.
func TestEveryoneIsCounted(t *testing.T) {
	s := small(2)

	for step, c := range RunSerial(s, nil).Counts {
		if c.S+c.I+c.R != s.Agents {
			t.Fatalf("step %d: %d + %d + %d is not %d", step, c.S, c.I, c.R, s.Agents)
		}
	}
}

// With an infection chance of 0, only the people ill at the start ever
// have it.
func TestNoSpreadWithZeroChance(t *testing.T) {
	s := small(3)
	s.InfectChance = 0

	r := RunSerial(s, nil)
	last := r.Counts[len(r.Counts)-1]

	if last.R != s.StartIll || last.S != s.Agents-s.StartIll {
		t.Fatalf("with chance 0 got %+v, want only the first %d recovered",
			last, s.StartIll)
	}
}

// With the article's settings, the disease reaches a good part of the
// population.
func TestOutbreakSpreads(t *testing.T) {
	r := RunSerial(Defaults(), nil)
	last := r.Counts[len(r.Counts)-1]

	if last.R < 100 {
		t.Fatalf("only %d of 500 caught it with the article's settings", last.R)
	}
}

// Someone ill at the start is still ill after StepsIll - 1 steps and
// recovered after StepsIll steps.
func TestRecoveryTakesStepsIll(t *testing.T) {
	s := small(1)
	s.InfectChance = 0
	s.StepsIll = 10

	r := RunSerial(s, nil)

	if r.Counts[9].I != s.StartIll || r.Counts[10].I != 0 {
		t.Fatalf("infected at step 9 and 10: %d and %d, want %d and 0",
			r.Counts[9].I, r.Counts[10].I, s.StartIll)
	}
}

// Nobody may leave the barrier before everyone has arrived, round
// after round.
func TestBarrierHoldsEveryoneBack(t *testing.T) {
	const parties, rounds = 8, 200

	b := NewBarrier(parties)

	var arrived atomic.Int64
	var wg sync.WaitGroup

	for p := 0; p < parties; p++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for r := 0; r < rounds; r++ {
				arrived.Add(1)
				b.Wait()

				if got := arrived.Load(); got < int64(parties*(r+1)) {
					t.Errorf("round %d: left the barrier after only %d arrivals", r, got)
				}
			}
		}()
	}

	wg.Wait()
}
