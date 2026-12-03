// Command contagion runs the contagion simulation and prints one line
// of results. It can also draw the run as a GIF and an SVG chart.
//
// Examples:
//
//	go run . -gif run.gif -curve curve.svg
//	go run . -mode parallel -workers 8 -agents 100000 -steps 200
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"contagion/render"
	"contagion/sim"
)

func main() {
	// the defaults shown in -h come from the article's settings
	d := sim.Defaults()

	// what to run
	mode := flag.String("mode", "serial", "naive, serial or parallel")
	workers := flag.Int("workers", runtime.NumCPU(), "worker goroutines (parallel mode)")
	serialGrid := flag.Bool("serial-grid", false, "parallel mode: build the grid on one worker")

	// the model
	agents := flag.Int("agents", d.Agents, "people in the population")
	world := flag.Float64("world", 0, "world width and height (0 = keep the article's density)")
	stepSize := flag.Float64("step", d.StepSize, "furthest move in x or y per step")
	radius := flag.Float64("radius", d.Radius, "infection distance")
	chance := flag.Float64("chance", d.InfectChance, "infection chance per infected neighbour per step")
	stepsIll := flag.Int("ill", d.StepsIll, "steps an agent stays infected")
	startIll := flag.Int("start-ill", d.StartIll, "agents infected at the start")
	steps := flag.Int("steps", d.Steps, "steps to simulate")
	seed := flag.Uint64("seed", d.Seed, "random seed")

	// output
	gifPath := flag.String("gif", "", "save an animation to this GIF file")
	curvePath := flag.String("curve", "", "save a chart to this SVG file")
	csvPath := flag.String("csv", "", "save the totals per step to this CSV file")
	frameEvery := flag.Int("frame-every", 0, "steps between GIF frames (0 = about 200 frames)")

	// read what was typed on the command line into the variables above
	flag.Parse()

	s := sim.Settings{
		Agents:       *agents,
		WorldSize:    *world,
		StepSize:     *stepSize,
		Radius:       *radius,
		InfectChance: *chance,
		StepsIll:     *stepsIll,
		StartIll:     *startIll,
		Steps:        *steps,
		Seed:         *seed,
	}

	// no -world given: grow the world with the population, so bigger runs
	// are just as crowded as the article's 500 agents
	if s.WorldSize == 0 {
		s.WorldSize = sim.DensityWorld(s.Agents)
	}

	// stop before running if a setting can't work
	if err := s.Validate(); err != nil {
		fail(err)
	}

	if *mode == "parallel" && *workers < 1 {
		fail(fmt.Errorf("workers must be at least 1"))
	}

	// drawing is optional, and slows the run down
	var observe sim.Observer
	var anim *render.Animation

	if *gifPath != "" {
		every := *frameEvery
		if every == 0 {
			every = max(s.Steps/200, 1)
		}

		anim = render.NewAnimation(480, s.WorldSize, every)
		observe = anim.Observe
	}

	// run the chosen version; used is the worker count we report
	var r sim.Result
	used := 1

	switch *mode {
	case "naive":
		r = sim.RunNaive(s, observe)
	case "serial":
		r = sim.RunSerial(s, observe)
	case "parallel":
		used = *workers
		r = sim.RunParallel(s, used, *serialGrid, observe)
	default:
		fail(fmt.Errorf("unknown mode %q: use naive, serial or parallel", *mode))
	}

	// the busiest step
	peak, peakStep := 0, 0

	for step, c := range r.Counts {
		if c.I > peak {
			peak, peakStep = c.I, step
		}
	}

	last := r.Counts[len(r.Counts)-1]

	// one line of name=value pairs, which benchmark.py reads
	fmt.Printf("mode=%s workers=%d agents=%d world=%.0f steps=%d seconds=%.6f "+
		"S=%d I=%d R=%d peak=%d peak_step=%d fingerprint=%016x\n",
		*mode, used, s.Agents, s.WorldSize, s.Steps, r.Elapsed.Seconds(),
		last.S, last.I, last.R, peak, peakStep, sim.Fingerprint(r.Final))

	// save whichever pictures and files were asked for
	if anim != nil {
		fmt.Println("note: seconds includes drawing the GIF; leave out -gif when timing")

		if err := anim.Save(*gifPath); err != nil {
			fail(err)
		}
	}

	if *curvePath != "" {
		if err := render.WriteCurve(*curvePath, r.Counts, s.Agents); err != nil {
			fail(err)
		}
	}

	if *csvPath != "" {
		if err := render.WriteCSV(*csvPath, r.Counts); err != nil {
			fail(err)
		}
	}
}

// fail prints the error and stops the program.
func fail(err error) {
	fmt.Fprintln(os.Stderr, "contagion:", err)
	os.Exit(2)
}
