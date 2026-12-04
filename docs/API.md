# Code documentation

Generated from the comments in the source code with `go doc`, Go's
built-in documentation tool. It lists every package, type and
function, including the unexported ones, with the comment written
above it.

To regenerate it, or to read the same thing in a terminal:

```bash
go doc -cmd -all -u .
go doc -all -u ./sim
go doc -all -u ./render
```

Contents:

- [Command contagion (main.go)](#command-contagion-maingo)
- [Package sim](#package-sim)
- [Package render](#package-render)

## Command contagion (main.go)

```text
package main // import "contagion"

Command contagion runs the contagion simulation and prints one line of results.
It can also draw the run as a GIF and an SVG chart.

Examples:

    go run . -gif run.gif -curve curve.svg
    go run . -mode parallel -workers 8 -agents 100000 -steps 200

FUNCTIONS

func fail(err error)
    fail prints the error and stops the program.

func main()
```

## Package sim

```text
package sim // import "contagion/sim"

Package sim is an agent-based SIR contagion simulation.

It has three runners that all apply the same rules:
  - RunNaive: one goroutine, checks every pair of agents (slow, simple)
  - RunSerial: one goroutine, uses a grid to find nearby agents
  - RunParallel: several goroutines that share the work

Given the same Settings, all three produce exactly the same result.

CONSTANTS

const (
	drawStartX uint64 = iota
	drawStartY
	drawMoveX
	drawMoveY
	drawInfect
)
    What a random number is for. Each use gets its own number, so moving and
    infecting never share one.


FUNCTIONS

func DensityWorld(agents int) float64
    DensityWorld returns the world size that keeps the article's density (500
    agents per 500 x 500) for any number of agents. The area grows with the
    agents, so the side grows with the square root: 4 times the agents gives a
    world twice as wide.

func Fingerprint(agents []Agent) uint64
    Fingerprint returns one number made from every agent's position, health and
    steps left. Two runs with the same fingerprint ended in the same state,
    so it is a quick way to compare serial and parallel.

func catchChance(p float64, n int) float64
    catchChance is the chance of catching it from n infected neighbours when
    each one passes it on with chance p: 1 - (1 - p)^n.

func clamp(v, size float64) float64
    clamp keeps v inside the world: an agent that would walk off the edge stops
    at it.

func infectedNearAll(cur, next []Agent, i int, r2 float64) int
    infectedNearAll does the same as infectedNear by checking every agent.
    It is slow, but simple enough to trust, so tests use it to check the grid.

func mix(x uint64) uint64
    mix scrambles the bits of x so that inputs that differ by one give unrelated
    outputs (the SplitMix64 mixing function).

func moveAgent(s *Settings, cur, next []Agent, i int, step uint64)
    moveAgent copies agent i from cur to next, moved by a random amount.
    It writes only next[i], so workers can move different agents at once.

func random(seed, step, agent, purpose uint64) float64
    random returns a number from 0 up to 1 that depends only on its inputs:
    the seed, the step, the agent and what the number is for.

    A normal generator hands out numbers in order, so with several workers
    the result would depend on which worker asked first. Here agent 7 at step
    3 always gets the same number, whichever worker handles it and whenever,
    so serial and parallel runs match exactly.

func share(n, parts, k int) (lo, hi int)
    share splits n items into parts nearly equal blocks and returns block k as
    the range lo up to (not including) hi. Blocks differ in size by at most one,
    and each block's hi is the next block's lo.

func updateHealth(s *Settings, cur, next []Agent, i int, step uint64, near int)
    updateHealth sets agent i's health in next.

    It reads health only from cur, the state at the start of the step.
    An agent infected during this step therefore cannot infect anyone until the
    next step, whatever order the agents are updated in. near is the number of
    infected agents within the radius.

    moveAgent has already copied the agent into next, so anything not changed
    here stays as it was. That is why recovered agents need no case: they just
    stay recovered.


TYPES

type Agent struct {
	X, Y   float64 // position in the world
	Status Health  // health state
	Left   int     // steps until recovery, while infected
}
    Agent is one person in the simulation.

func NewPopulation(s Settings) []Agent
    NewPopulation places every agent at random and infects the first StartIll of
    them. The positions are random, so which agents start ill does not matter.

type Barrier struct {
	mu      sync.Mutex
	cond    *sync.Cond
	parties int    // goroutines that must arrive
	waiting int    // goroutines that have arrived this round
	round   uint64 // goes up by one each time everyone has arrived
}
    Barrier makes a fixed number of goroutines wait for each other: none gets
    past Wait until all of them have called it. It can be reused round after
    round.

    Go has no barrier of its own, so this one is built from a mutex and a
    condition variable.

func NewBarrier(parties int) *Barrier
    NewBarrier returns a barrier for the given number of goroutines.

func (b *Barrier) Wait()
    Wait blocks until all parties have called Wait in this round.

    The last goroutine to arrive starts a new round and wakes the others.
    Each waiter checks that the round has changed, rather than only that it was
    woken, because a condition variable can wake a goroutine early.

type Counts struct {
	S, I, R int
}
    Counts is how many agents are in each health state.

func CountAgents(agents []Agent) Counts
    CountAgents returns how many agents are in each health state.

func (c *Counts) add(h Health)
    add adds one agent with health h to the right total. Both CountAgents and
    the parallel workers use it, so they always count the same way.

type Grid struct {
	cols   int     // cells across (and down) the world
	scale  float64 // cols / world size: turns a position into a column
	start  []int32 // where each cell's agents begin in order
	count  []int32 // infected agents per cell, while building
	cursor []int32 // next free place per cell, while building
	cell   []int32 // the cell each infected agent is in
	order  []int32 // infected agent numbers, sorted by cell
}
    Grid sorts the infected agents into square cells at least Radius wide.
    An infected agent within Radius of a healthy one is then in the healthy
    agent's cell or a neighbouring cell, so each healthy agent only checks 9
    cells instead of the whole population.

    Only infected agents go in, because they are the only ones a healthy agent
    needs to find. The infected agents in cell c are order[start[c]:start[c+1]].

func newGrid(s *Settings) *Grid
    newGrid makes an empty grid for these settings.

    Cells are at least Radius wide, and wide enough that there are no more
    cells than agents, which keeps memory and clearing time in line with the
    population.

func (g *Grid) build(cur, next []Agent)
    build sorts the infected agents into cells on one goroutine (a counting
    sort): count them in each cell, work out where each cell starts, then place
    each one. Who is infected comes from cur, the start of the step; where they
    are comes from next, after the move.

func (g *Grid) cellOf(x, y float64) int
    cellOf returns the cell that position (x, y) falls in. Cells are numbered
    row by row: cell = row * cols + column.

func (g *Grid) infectedNear(next []Agent, i int, r2 float64) int
    infectedNear counts the agents within the radius of agent i that were
    infected at the start of the step, using positions after this step's move.

type Health int
    Health is an agent's disease state.

const (
	Susceptible Health = iota // healthy, can catch it
	Infected                  // ill, can pass it on
	Recovered                 // had it, now immune
)
    The three SIR states.

type Observer func(step int, agents []Agent)
    Observer is called with the population at step 0 and after every step,
    for example to draw a frame. It must not change the agents. Pass nil when
    timing a run, so that drawing is not timed.

type Result struct {
	Counts  []Counts      // totals at step 0, 1, ..., Steps
	Final   []Agent       // the population after the last step
	Elapsed time.Duration // time spent on the steps, not the setup
}
    Result is what a run produces.

func RunNaive(s Settings, observe Observer) Result
    RunNaive runs the simulation on one goroutine, checking every pair of
    agents. It is used to check that the grid gives the same answer.

func RunParallel(s Settings, workers int, serialGrid bool, observe Observer) Result
    RunParallel runs the simulation on several goroutines (workers).

    It applies the same rules as RunSerial, in the same order, so it gives
    exactly the same result. What changes is who does the work: each worker owns
    a fixed block of agents and a fixed block of grid cells, and writes only to
    those. Between phases every worker waits at a barrier, so no phase reads
    data that another is still writing.

    With serialGrid set, worker 0 builds the grid alone while the others wait.
    That is slower, and is there to measure the effect of leaving part of a step
    serial (Amdahl's law).

func RunSerial(s Settings, observe Observer) Result
    RunSerial runs the simulation on one goroutine, using the grid to find
    nearby agents. It is the fastest serial version, so it is the baseline for
    absolute speed-up.

func runSerial(s Settings, useGrid bool, observe Observer) Result
    runSerial is RunSerial with or without the grid.

    Each step: move everyone into next, find who is near whom, update health
    from cur into next, then swap cur and next.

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
    Settings holds every number the simulation uses.

func Defaults() Settings
    Defaults returns the settings used in the reference article: 500 agents in a
    500 x 500 world, 10 of them infected at the start.

func (s Settings) Validate() error
    Validate returns an error for the first setting that cannot work, or nil if
    they are all fine. main calls it before every run.

type slot struct {
	Counts
	_ [64 - 24]byte
}
    slot holds one worker's totals, padded to a 64-byte cache line so that
    workers saving their totals at the same time do not slow each other down
    (false sharing). Counts is 3 ints, 24 bytes, so 40 bytes of padding fill the
    rest of the line.

```

## Package render

```text
package render // import "contagion/render"

Package render turns simulation results into pictures: an animated GIF of the
agents and an SVG chart of the totals over time.

CONSTANTS

const (
	paintBackground uint8 = iota
	paintHealthy
	paintIll
	paintImmune
)
    palette indexes for the GIF

const barHeight = 12
    barHeight is the strip under each frame showing the share of healthy,
    infected and recovered agents.


VARIABLES

var (
	background = color.RGBA{255, 255, 255, 255}
	healthy    = color.RGBA{55, 138, 221, 255}
	ill        = color.RGBA{226, 75, 74, 255}
	immune     = color.RGBA{170, 169, 164, 255}
)
    colours used in every picture

var palette = color.Palette{background, healthy, ill, immune}

FUNCTIONS

func WriteCSV(path string, counts []sim.Counts) error
    WriteCSV saves the totals at every step as comma-separated values, one row
    per step, so they can be opened in a spreadsheet.

func WriteCurve(path string, counts []sim.Counts, agents int) error
    WriteCurve saves an SVG line chart of the healthy, infected and recovered
    totals at every step. The SVG is written as plain text, so no drawing
    library is needed.


TYPES

type Animation struct {
	size   int     // frame width and height in pixels
	world  float64 // world size, to scale positions to pixels
	every  int     // keep one frame every this many steps
	frames []*image.Paletted
	delays []int
}
    Animation collects frames while a simulation runs and saves them as an
    animated GIF.

func NewAnimation(size int, world float64, every int) *Animation
    NewAnimation returns an empty animation of size x size pixels that keeps one
    frame every `every` steps.

func (a *Animation) Observe(step int, agents []sim.Agent)
    Observe draws a frame. It matches sim.Observer, so it can be passed straight
    to a run.

func (a *Animation) Save(path string) error
    Save writes the animation to a GIF file. The last frame is held for two
    seconds before it loops.

func (a *Animation) drawBar(img *image.Paletted, c sim.Counts, total int)
    drawBar paints the strip under the frame: healthy, then infected, then
    recovered, each as wide as its share of the population.

func (a *Animation) drawDot(img *image.Paletted, ag sim.Agent, dot int)
    drawDot paints one agent as a square of side dot.

```
