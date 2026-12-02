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

	write := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[:], v)
		h.Write(buf[:])
	}

	for i := range agents {
		write(math.Float64bits(agents[i].X))
		write(math.Float64bits(agents[i].Y))
		write(uint64(agents[i].Status))
		write(uint64(agents[i].Left))
	}

	return h.Sum64()
}
