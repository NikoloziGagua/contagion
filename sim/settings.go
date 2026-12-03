// Package sim is an agent-based SIR contagion simulation.
//
// It has three runners that all apply the same rules:
//   - RunNaive: one goroutine, checks every pair of agents (slow, simple)
//   - RunSerial: one goroutine, uses a grid to find nearby agents
//   - RunParallel: several goroutines that share the work
//
// Given the same Settings, all three produce exactly the same result.
package sim

import (
	"errors"
	"math"
)

// Settings holds every number the simulation uses.
type Settings struct {
	Agents       int     // people in the population
	WorldSize    float64 // width and height of the square world
	StepSize     float64 // furthest an agent moves in x or y per step
	Radius       float64 // distance at which the disease can pass on
	InfectChance float64 // chance per infected neighbour per step
	StepsIll     int     // steps an agent stays infected
	StartIll     int     // agents infected at step 0
	Steps        int     // steps to simulate
	Seed         uint64  // the same seed always gives the same run
}

// Defaults returns the settings used in the reference article:
// 500 agents in a 500 x 500 world, 10 of them infected at the start.
func Defaults() Settings {
	return Settings{
		Agents:       500,
		WorldSize:    500,
		StepSize:     5,
		Radius:       10,
		InfectChance: 0.7,
		StepsIll:     50,
		StartIll:     10,
		Steps:        500,
		Seed:         1,
	}
}

// DensityWorld returns the world size that keeps the article's density
// (500 agents per 500 x 500) for any number of agents. The area grows
// with the agents, so the side grows with the square root: 4 times the
// agents gives a world twice as wide.
func DensityWorld(agents int) float64 {
	return 500 * math.Sqrt(float64(agents)/500)
}

// Validate returns an error for the first setting that cannot work, or
// nil if they are all fine. main calls it before every run.
func (s Settings) Validate() error {
	switch {
	case s.Agents < 1:
		return errors.New("agents must be at least 1")
	case s.Agents > math.MaxInt32:
		return errors.New("agents must fit in an int32")
	case s.WorldSize <= 0:
		return errors.New("world size must be above 0")
	case s.StepSize < 0:
		return errors.New("step size cannot be negative")
	case s.Radius <= 0:
		return errors.New("radius must be above 0")
	case s.InfectChance < 0 || s.InfectChance > 1:
		return errors.New("infection chance must be from 0 to 1")
	case s.StepsIll < 1:
		return errors.New("steps ill must be at least 1")
	case s.StartIll < 0 || s.StartIll > s.Agents:
		return errors.New("starting infections must be from 0 to agents")
	case s.Steps < 0:
		return errors.New("steps cannot be negative")
	}

	return nil
}
