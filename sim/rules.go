// The rules of the model: where everyone starts, how they move each
// step, and how they catch the disease and get better.

package sim

import "math"

// NewPopulation places every agent at random and infects the first
// StartIll of them. The positions are random, so which agents start ill
// does not matter.
func NewPopulation(s Settings) []Agent {
	agents := make([]Agent, s.Agents)

	for i := range agents {
		id := uint64(i)
		agents[i].X = random(s.Seed, 0, id, drawStartX) * s.WorldSize
		agents[i].Y = random(s.Seed, 0, id, drawStartY) * s.WorldSize

		if i < s.StartIll {
			agents[i].Status = Infected
			agents[i].Left = s.StepsIll
		}
	}

	return agents
}

// moveAgent copies agent i from cur to next, moved by a random amount.
// It writes only next[i], so workers can move different agents at once.
func moveAgent(s *Settings, cur, next []Agent, i int, step uint64) {
	a := cur[i]
	id := uint64(i)

	// turn 0..1 into -1..1, so agents can move left as well as right
	dx := 2*random(s.Seed, step, id, drawMoveX) - 1
	dy := 2*random(s.Seed, step, id, drawMoveY) - 1

	a.X = clamp(a.X+s.StepSize*dx, s.WorldSize)
	a.Y = clamp(a.Y+s.StepSize*dy, s.WorldSize)

	next[i] = a
}

// clamp keeps v inside the world: an agent that would walk off the
// edge stops at it.
func clamp(v, size float64) float64 {
	if v < 0 {
		return 0
	}

	if v > size {
		return size
	}

	return v
}

// updateHealth sets agent i's health in next.
//
// It reads health only from cur, the state at the start of the step.
// An agent infected during this step therefore cannot infect anyone
// until the next step, whatever order the agents are updated in. near
// is the number of infected agents within the radius.
//
// moveAgent has already copied the agent into next, so anything not
// changed here stays as it was. That is why recovered agents need no
// case: they just stay recovered.
func updateHealth(s *Settings, cur, next []Agent, i int, step uint64, near int) {
	switch cur[i].Status {
	case Infected:
		// one step closer to getting better
		next[i].Left = cur[i].Left - 1

		if next[i].Left <= 0 {
			next[i].Status = Recovered
			next[i].Left = 0
		}

	case Susceptible:
		// nobody ill close by, so they can't catch it this step
		if near == 0 {
			return
		}

		// they catch it if the random number lands below the chance
		roll := random(s.Seed, step, uint64(i), drawInfect)

		if roll < catchChance(s.InfectChance, near) {
			next[i].Status = Infected
			next[i].Left = s.StepsIll
		}
	}
}

// catchChance is the chance of catching it from n infected neighbours
// when each one passes it on with chance p: 1 - (1 - p)^n.
func catchChance(p float64, n int) float64 {
	return 1 - math.Pow(1-p, float64(n))
}
