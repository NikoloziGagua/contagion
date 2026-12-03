// A fingerprint of a run's final state, used to check that two runs
// ended up exactly the same.

package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math"
)

// Fingerprint returns one number made from every agent's position,
// health and steps left. Two runs with the same fingerprint ended in
// the same state, so it is a quick way to compare serial and parallel.
func Fingerprint(agents []Agent) uint64 {
	h := fnv.New64a()

	var buf [8]byte

	// write feeds one 64-bit number into the hash as 8 bytes
	write := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[:], v)
		h.Write(buf[:])
	}

	// Float64bits gives the exact bits of a position, so even the
	// smallest difference changes the fingerprint
	for i := range agents {
		write(math.Float64bits(agents[i].X))
		write(math.Float64bits(agents[i].Y))
		write(uint64(agents[i].Status))
		write(uint64(agents[i].Left))
	}

	return h.Sum64()
}
