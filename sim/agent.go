// The people in the simulation, their three health states, and how we
// count how many people are in each state.

package sim

// Health is an agent's disease state.
type Health int

// The three SIR states.
const (
	Susceptible Health = iota // healthy, can catch it
	Infected                  // ill, can pass it on
	Recovered                 // had it, now immune
)

// Agent is one person in the simulation.
type Agent struct {
	X, Y   float64 // position in the world
	Status Health  // health state
	Left   int     // steps until recovery, while infected
}

// Counts is how many agents are in each health state.
type Counts struct {
	S, I, R int
}

// add adds one agent with health h to the right total. Both
// CountAgents and the parallel workers use it, so they always count
// the same way.
func (c *Counts) add(h Health) {
	switch h {
	case Susceptible:
		c.S++
	case Infected:
		c.I++
	default:
		c.R++
	}
}

// CountAgents returns how many agents are in each health state.
func CountAgents(agents []Agent) Counts {
	var c Counts

	for i := range agents {
		c.add(agents[i].Status)
	}

	return c
}
