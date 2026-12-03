// A barrier: the point where the parallel workers wait for each other
// between the parts of a step.

package sim

import "sync"

// Barrier makes a fixed number of goroutines wait for each other: none
// gets past Wait until all of them have called it. It can be reused
// round after round.
//
// Go has no barrier of its own, so this one is built from a mutex and
// a condition variable.
type Barrier struct {
	mu      sync.Mutex
	cond    *sync.Cond
	parties int    // goroutines that must arrive
	waiting int    // goroutines that have arrived this round
	round   uint64 // goes up by one each time everyone has arrived
}

// NewBarrier returns a barrier for the given number of goroutines.
func NewBarrier(parties int) *Barrier {
	b := &Barrier{parties: parties}
	b.cond = sync.NewCond(&b.mu)

	return b
}

// Wait blocks until all parties have called Wait in this round.
//
// The last goroutine to arrive starts a new round and wakes the others.
// Each waiter checks that the round has changed, rather than only that
// it was woken, because a condition variable can wake a goroutine early.
func (b *Barrier) Wait() {
	b.mu.Lock()
	defer b.mu.Unlock()

	round := b.round
	b.waiting++

	// the last one to arrive resets the count for the next use and
	// wakes everyone up
	if b.waiting == b.parties {
		b.waiting = 0
		b.round++
		b.cond.Broadcast()

		return
	}

	// everyone else sleeps (cond.Wait lets go of the lock while asleep)
	// until the round has moved on
	for round == b.round {
		b.cond.Wait()
	}
}
