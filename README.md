# Contagion – Concurrent Disease Simulation

## 1. Licence

Developed for educational purposes as part of the
Concurrent Development module at SETU.

The final software licence is to be agreed by the
project team.

## 2. Authors

- Emma Saliu
- Nikolozi Gagua
- Lasha

## 3. Project Overview

Contagion is an agent-based disease simulation
developed in Go. It models the spread of an
infectious disease through a population of agents
moving within a simulated environment.

The simulation follows the SIR model:

- Susceptible (S): Agents that can become infected.
- Infected (I): Agents that can spread the disease.
- Recovered (R): Agents that have recovered and
  are immune to further infection.

By default, infected agents recover after 50
simulation steps.

The project compares three implementations:

- Serial: An optimised sequential implementation.
- Parallel: A concurrent implementation that
  distributes work across multiple workers.
- Naive: An all-pairs implementation used to
  demonstrate the impact of algorithm optimisation.

All three give exactly the same result for the
same settings and seed.

The main objective is to investigate how concurrency
affects execution time, scalability and efficiency
while maintaining simulation correctness.

## 4. Installation and Setup

### Requirements

- Go 1.26 or later
- Git
- Python 3 (for benchmarking)
- Matplotlib (for generating performance graphs)

On Windows, run everything inside WSL (see
section 12).

### Clone the Repository

```bash
git clone https://github.com/NikoloziGagua/contagion.git
cd contagion
```

### Build the Program

```bash
go build -o contagion .
```

### Run the Serial Simulation

```bash
./contagion -mode serial
```

### Run the Parallel Simulation

```bash
./contagion -mode parallel -workers 4
```

### Run the Naive Simulation

```bash
./contagion -mode naive
```

### Output

Each run prints one line of results, for example:

```text
mode=serial workers=1 agents=500 world=500 steps=500 seconds=0.016397 S=167 I=0 R=333 peak=122 peak_step=49 fingerprint=65c1381884a9348b
```

| Field | Meaning |
|---|---|
| seconds | Time spent on the steps (setup is not timed) |
| S, I, R | Susceptible, infected and recovered at the end |
| peak | Most agents infected at the same time |
| peak_step | The step when that happened |
| fingerprint | One number summing up the final state of every agent |

## 5. Simulation Options

| Option | Description | Default |
|---|---|---|
| -mode | naive, serial or parallel | serial |
| -workers | Worker goroutines (parallel mode) | CPU threads |
| -serial-grid | Parallel mode: one worker builds the grid while the others wait (experiment 5) | Off |
| -agents | Population size | 500 |
| -world | World width and height (0 keeps the article's density) | 0 |
| -step | Furthest move in x or y per step | 5 |
| -radius | Infection distance | 10 |
| -chance | Infection chance per infected neighbour per step | 0.7 |
| -ill | Steps an agent stays infected | 50 |
| -start-ill | Initially infected agents | 10 |
| -steps | Simulation iterations | 500 |
| -seed | Random seed | 1 |
| -gif | Save an animation to this GIF file | Off |
| -curve | Save an SVG chart of S, I and R over time | Off |
| -csv | Save the totals per step to this CSV file | Off |
| -frame-every | Steps between GIF frames (0 = about 200 frames) | 0 |

The defaults are the settings from the reference
article: 500 agents in a 500 x 500 world.

When `-world` is left at 0, the world grows with
the population so that every run is as crowded as
the article's (500 agents per 500 x 500).

Example:

```bash
./contagion -mode parallel -workers 8 -agents 100000 -steps 100 -start-ill 1000
```

## 6. Visualisation

The simulation supports GIF animations, SVG
infection curves and CSV files of the totals.

```bash
go run . -gif run.gif -curve curve.svg -csv totals.csv
```

A run with the default settings:

![Animation of a run with the default settings](run.gif)

Blue agents are healthy, red are infected and grey
have recovered. The bar under the picture shows the
share of each.

![Healthy, infected and recovered over time](curve.svg)

Visualisation is disabled during benchmarking
to avoid introducing rendering overhead. When
`-gif` is used, the printed time includes drawing.

## 7. How It Works

### Each step

1. Every agent moves a random amount, up to `-step`
   in x and in y, and stops at the edge of the world.
2. A healthy agent with infected agents within
   `-radius` may catch the disease. With n infected
   neighbours the chance is 1 - (1 - chance)^n.
3. An infected agent counts down `-ill` steps and
   then recovers, and is immune from then on.

Health is always read from the state at the start
of the step and written to a second copy (double
buffering). The two copies swap at the end of the
step. So someone infected during a step cannot pass
it on until the next step, whatever order the agents
are updated in.

### Serial version and the grid

Checking every pair of agents (the naive version)
takes agents x agents checks per step, which is far
too slow for a million agents.

The serial version sorts the infected agents into a
grid of square cells at least one radius wide. An
infected agent close enough to pass it on must then
be in the same cell or one of the 8 around it, so
each healthy agent only checks those 9 cells.

The grid is rebuilt every step with a counting sort:
count the infected agents in each cell, work out
where each cell's agents begin in one shared list,
then place each agent.

### Parallel version

- Each worker goroutine owns a fixed block of agents
  and a fixed block of grid cells, and only writes to
  those.
- A step is split into phases (move, count the grid,
  total each block of cells, work out where cells
  start, place agents in cells, update health, swap).
  A barrier between phases makes every worker wait
  until all have finished the phase, so no phase reads
  data that another worker is still writing.
- Go has no barrier, so `sim/barrier.go` builds one
  from a mutex and a condition variable.
- Two workers can have agents in the same grid cell,
  so the grid counts and places agents with atomic
  adds, which can't lose an update.
- Worker 0 alone swaps the two copies and records the
  step's totals.
- Each worker's totals sit in their own 64-byte slot,
  so workers writing at the same time don't slow each
  other down through false sharing.

### Why serial and parallel give identical results

- Every random number is worked out from the seed,
  the step, the agent and what it is for. It doesn't
  depend on which worker handles the agent or when.
- Double buffering means the update order doesn't
  matter.
- Neighbour counts are whole numbers, so adding them
  up in a different order gives the same total.

### Code structure

| File | What it does |
|---|---|
| main.go | Command-line options, runs the chosen version, prints the result |
| sim/settings.go | All settings, the defaults, the density rule and setting checks |
| sim/agent.go | Agents, health states and counting |
| sim/random.go | Random numbers that don't depend on order |
| sim/rules.go | Starting positions, moving, catching it and recovering |
| sim/grid.go | The grid of infected agents and the neighbour search |
| sim/serial.go | The serial and naive versions |
| sim/parallel.go | The parallel version |
| sim/barrier.go | The barrier the workers wait at |
| sim/fingerprint.go | One number for a run's final state |
| sim/sim_test.go | Correctness tests |
| render/animation.go | The GIF animation |
| render/curve.go | The SVG chart and the CSV file |

## 8. Testing and Correctness

Run the correctness tests:

```bash
go test ./sim
```

Run the Go race detector:

```bash
go test -race ./sim
```

The tests check that:

- The grid finds exactly the same neighbours as
  checking every pair.
- The parallel version matches the serial version
  for 1, 2, 3, 4, 7, 8 and 16 workers, with and
  without the serial grid.
- More workers than agents still works.
- The same seed always gives the same run.
- No agent goes missing: S + I + R is the whole
  population at every step.
- The disease doesn't spread with a chance of 0,
  and does spread with the article's settings.
- Recovery takes exactly the set number of steps.
- No goroutine gets past the barrier before all
  have arrived.

Each simulation generates a fingerprint representing
its final state. Matching fingerprints are used
to verify consistency between implementations.

## 9. Benchmarking

The benchmark.py script automates performance
measurement across six experiments:

| # | Experiment | Agents | Workers |
|---|---|---|---|
| 1 | Main speed-up | 1,000,000 | 1 to 16 |
| 2 | Medium population | 100,000 | 1 to 16 |
| 3 | Small populations and concurrency overhead | 500 and 10,000 | 1 to 16 |
| 4 | Weak scaling | 62,500 per worker | 1 to 16 |
| 5 | Amdahl's law (serial grid) | 1,000,000 | 1 to 16 |
| 6 | Naive versus optimised serial | 500, 2,000 and 5,000 | 1 |

Every experiment runs 100 steps with 1% of the
agents infected at the start, seed 1, and the
world sized to keep the article's density.

Each full benchmark configuration is executed
10 times.

The script records:

- Individual execution times
- Median execution time
- Minimum and maximum execution times
- Absolute speed-up
- Relative speed-up
- Parallel efficiency
- Simulation fingerprints
- The machine it ran on (system_info.txt: CPU,
  logical CPUs, RAM, Go version and git commit)

Definitions:

- Absolute speed-up = serial time / parallel time
- Relative speed-up = parallel time with 1 worker /
  parallel time
- Efficiency = speed-up / workers (100% is perfect)
- Weak scaling efficiency = time with 1 worker /
  time with n workers (each worker has the same
  amount of work)

Every run's fingerprint is compared with a serial
run of the same settings. The benchmark stops if
they ever differ.

### Quick Benchmark Test

```bash
python3 benchmark.py --quick
```

Quick mode is intended for testing the benchmarking
script and does not produce final performance results.

### Run All Experiments

```bash
python3 benchmark.py
```

### Run an Individual Experiment

```bash
python3 benchmark.py --experiment 1
```

Running all experiments saves
summary_results_all.csv. Running them one at a time
saves summary_results_1.csv, summary_results_2.csv
and so on. graphs.py can read either.

Final benchmark measurements must be collected
on the same machine using consistent conditions:
plugged in, with nothing else running.

## 10. Performance Graphs

Create a Python virtual environment:

```bash
python3 -m venv .venv
source .venv/bin/activate
```

On Ubuntu or WSL, creating the environment may
first need:

```bash
sudo apt install python3-venv
```

Install Matplotlib:

```bash
python -m pip install matplotlib
```

Generate preliminary graphs:

```bash
python graphs.py --quick
```

Generate final graphs after running the full
benchmark experiments:

```bash
python graphs.py
```

Graphs are drawn for every experiment that has
results. Experiments not run yet are skipped.

The generated graphs include execution time,
speed-up, efficiency, weak scaling, Amdahl's law
and algorithm comparisons.

## 11. Results

Final results will come from benchmark.py (results/)
and graphs.py (graphs/).

Preliminary single runs, for reference only:
1,000,000 agents, 100 steps, 10,000 infected at the
start, on an AMD Ryzen 7 6800H (8 cores, 16 threads)
in WSL 2 with Go 1.26.8.

| Version | Workers | Seconds | Absolute speed-up | Relative speed-up |
|---|---|---|---|---|
| Serial | 1 | 16.28 | 1.00 | |
| Parallel | 1 | 16.48 | 0.99 | 1.00 |
| Parallel | 4 | 5.31 | 3.07 | 3.10 |
| Parallel | 8 | 3.25 | 5.01 | 5.07 |
| Parallel | 16 | 2.26 | 7.21 | 7.29 |

Every run gave the same fingerprint
(a284eb0fbee2baaa).

Points the final analysis should explain:

- Why 1 worker is slightly slower than the serial
  version (barriers, atomic adds).
- Why speed-up grows more slowly past 8 workers
  (8 physical cores, 16 threads that share them,
  and memory bandwidth).
- How much time workers lose waiting at barriers,
  and the work only worker 0 does each step.
- Why small populations gain little or even slow
  down with more workers (experiment 3).
- How much the serial grid costs (experiment 5,
  Amdahl's law).

## 12. Libraries and Platform Issues

The Go simulation uses the Go standard library.

The benchmarking script uses Python's standard
library, including subprocess, csv, statistics,
argparse and pathlib.

Matplotlib is used to generate performance graphs.

The project can be executed on macOS and Linux.
Windows users may use Windows Subsystem for
Linux (WSL).

Windows Smart App Control may prevent locally
compiled Go executables from running.

On Ubuntu or WSL, the race detector may require
GCC and libc development libraries:

```bash
sudo apt install gcc libc6-dev
```

WSL only sees part of the machine's memory by
default, so the RAM in system_info.txt may be lower
than the laptop's total.

Ensure that the installed Go version meets the
project requirements.

## 13. Project Files

| File or Folder | Description |
|---|---|
| main.go | Main entry point and command-line options |
| go.mod | Go module configuration |
| sim/ | Simulation logic and correctness tests |
| render/ | Simulation visualisation |
| benchmark.py | Automated benchmarking script |
| graphs.py | Performance graph generation |
| run.gif | Animation of a run with the default settings |
| curve.svg | Chart of the same run |
| README.md | Project documentation |
| .gitignore | Files excluded from version control |
| .gitattributes | Git file handling configuration |
| results/ | Final benchmark CSV files |
| graphs/ | Final performance graphs |
| quick_results/ | Preliminary benchmark measurements |
| quick_graphs/ | Preliminary performance graphs |

## 14. To-Do List

- [x] Verify serial and parallel execution
- [x] Run correctness tests
- [x] Run the race detector
- [x] Verify matching simulation fingerprints
- [x] Develop automated benchmarking script
- [x] Test all six benchmark experiments in quick mode
- [x] Develop automated graph generation script
- [x] Finalise simulation code
- [ ] Complete full benchmark experiments
- [ ] Analyse final performance results
- [ ] Complete project report
- [ ] Prepare for project viva

## 15. References

Simulation 102: Agent-Based Disease Modeling.

https://medium.com/@ln8378/simulation-102-agent-based-disease-modeling-17307f2de2f3

Go Documentation.

https://go.dev/doc/

Go sync and sync/atomic packages.

https://pkg.go.dev/sync

https://pkg.go.dev/sync/atomic

Matplotlib Documentation.

https://matplotlib.org/stable/
