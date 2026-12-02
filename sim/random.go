package sim

// What a random number is for. Each use gets its own number, so moving
// and infecting never share one.
const (
	drawStartX uint64 = iota
	drawStartY
	drawMoveX
	drawMoveY
	drawInfect
)

// random returns a number from 0 up to 1 that depends only on its
// inputs: the seed, the step, the agent and what the number is for.
//
// A normal generator hands out numbers in order, so with several
// workers the result would depend on which worker asked first. Here
// agent 7 at step 3 always gets the same number, whichever worker
// handles it and whenever, so serial and parallel runs match exactly.
func random(seed, step, agent, purpose uint64) float64 {
	h := mix(seed)
	h = mix(h ^ step)
	h = mix(h ^ agent)
	h = mix(h ^ purpose)

	return float64(h>>11) / (1 << 53)
}

// mix scrambles the bits of x so that inputs that differ by one give
// unrelated outputs (the SplitMix64 mixing function).
func mix(x uint64) uint64 {
	x += 0x9E3779B97F4A7C15
	x = (x ^ (x >> 30)) * 0xBF58476D1CE4E5B9
	x = (x ^ (x >> 27)) * 0x94D049BB133111EB

	return x ^ (x >> 31)
}
