# Contagion – Concurrent Disease Simulation

## 1. Licence

Released under the MIT License: see
[LICENSE.md](LICENSE.md).

Developed for educational purposes as part of the
Concurrent Development module at SETU.

## 2. Authors

- Emma Saliu
- Nikolozi Gagua
- Lasha Japaridze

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

Every function has a comment explaining what it
does. [docs/API.md](docs/API.md) collects them all,
generated with `go doc -all -u ./sim` (and the same
for `./render` and the command).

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
and algorithm comparisons. The final graphs are in
graphs/, and the main ones are shown in section 11.

## 11. Results

All results are in results/ and all graphs in
graphs/. Machine: AMD Ryzen 7 6800H (8 cores,
16 threads, 512 KiB L2 per core, 16 MiB L3) in
WSL 2 with Go 1.26.8 and 7.4 GiB of RAM visible
to WSL. Times are the median of 10 runs; the CSV
files also give the minimum and maximum.
Experiment 1 was run in an earlier session than
experiments 2 to 6, on the same machine and code.

Every timed run gave the same fingerprint as the
serial version with the same settings.

### The cache explains most of the results

The serial version's cost per agent per step
depends on whether the data fits in the cache:

| Agents | 500 | 5,000 | 10,000 | 100,000 | 1,000,000 |
|---|---|---|---|---|---|
| Data (agents + grid) | 42 KB | 420 KB | 0.84 MB | 8.4 MB | 84 MB |
| Nanoseconds per agent per step | 50 | 51 | 52 | 63 | 113 |

Each agent needs about 84 bytes: 2 x 32 bytes for
the two copies of the population and about 20
bytes of grid. Up to 100,000 agents the data fits
in the L3 cache. At 1,000,000 it does not, so every
step goes to RAM and each agent costs about twice
as much.

### Experiment 1: main speed-up (1,000,000 agents)

| Version | Workers | Median (s) | Absolute speed-up | Relative speed-up | Relative efficiency |
|---|---|---|---|---|---|
| Serial | 1 | 11.318 | 1.00 | | |
| Parallel | 1 | 11.104 | 1.02 | 1.00 | 1.00 |
| Parallel | 2 | 5.356 | 2.11 | 2.07 | 1.04 |
| Parallel | 4 | 2.905 | 3.90 | 3.82 | 0.96 |
| Parallel | 6 | 2.244 | 5.04 | 4.95 | 0.82 |
| Parallel | 8 | 2.042 | 5.54 | 5.44 | 0.68 |
| Parallel | 10 | 1.981 | 5.71 | 5.61 | 0.56 |
| Parallel | 12 | 1.809 | 6.26 | 6.14 | 0.51 |
| Parallel | 14 | 1.721 | 6.58 | 6.45 | 0.46 |
| Parallel | 16 | 2.343 | 4.83 | 4.74 | 0.30 |

![Speed-up with 1,000,000 agents](graphs/experiment_1_1000000_speedup.png)

- Scaling is almost perfect up to 4 workers.
- 1 parallel worker is as fast as serial. The
  difference is within the noise (serial runs
  ranged from 10.5 to 14.0 s). The parallel version
  pays for barriers and atomic adds, but counts S, I
  and R while updating, where the serial version
  makes an extra pass over every agent.
- Efficiency falls from 6 workers on, and gains are
  small past 8:
  - the data is far bigger than the cache, and all
    cores share the same memory bandwidth;
  - past 8 workers, two workers share each physical
    core;
  - the clock is lower when many cores are busy.
- The Karp-Flatt metric (the serial fraction
  estimated from the speed-up) grows from 0.016 at
  4 workers to 0.067 at 8 and 0.090 at 14. A fixed
  serial part would keep it constant, so the losses
  come from overheads that grow with the number of
  workers, not from code that runs serially.
- 16 workers was slower than 14. In experiments 2
  and 5, run in a later session, 16 workers was the
  fastest, so this was most likely interference in
  that session. With all 16 logical CPUs busy, any
  pause of one worker holds up all the others at
  the next barrier.

### Experiment 2: medium population (100,000 agents)

| Workers | Serial | 1 | 2 | 4 | 8 | 12 | 16 |
|---|---|---|---|---|---|---|---|
| Median (s) | 0.634 | 0.647 | 0.440 | 0.269 | 0.186 | 0.174 | 0.164 |
| Absolute speed-up | 1.00 | 0.98 | 1.44 | 2.36 | 3.41 | 3.65 | 3.86 |

The best speed-up is 3.9x, against 6.6x with
1,000,000 agents. Compared with ideal (serial time
/ workers), every worker count loses about the same
1 ms per step. A fixed cost per step acts like a
serial part (Karp-Flatt is a steady 0.19 to 0.20
from 6 workers on). That is about 20% of a 6 ms
step here, but only about 1% of a 113 ms step with
1,000,000 agents. Our best explanation is the cost
of waking workers at the 7 barriers per step: Go
puts a goroutine's thread to sleep when it waits
for more than a moment, and waking it again is
slow, especially inside a virtual machine. We have
not measured this directly.

### Experiment 3: small populations

| Agents | Serial | 1 worker | 2 | 4 | 8 | 16 |
|---|---|---|---|---|---|---|
| 500: median (ms) | 2.5 | 3.3 | 3.6 | 6.3 | 6.1 | 8.0 |
| 500: absolute speed-up | 1.00 | 0.77 | 0.70 | 0.40 | 0.41 | 0.32 |
| 10,000: median (ms) | 52 | 54 | 60 | 44 | 35 | 33 |
| 10,000: absolute speed-up | 1.00 | 0.98 | 0.87 | 1.18 | 1.48 | 1.58 |

With 500 agents the parallel version is always
slower than serial, and gets slower with every
worker added. A step has about 25 microseconds of
real work, but 7 barriers. With 10,000 agents it
needs 4 workers to beat serial, and reaches 1.6x.
Parallelism only pays off when each step has much
more work than the synchronisation costs.

### Experiment 4: weak scaling (62,500 agents per worker)

| Workers | 1 | 2 | 4 | 8 | 12 | 16 |
|---|---|---|---|---|---|---|
| Agents | 62,500 | 125,000 | 250,000 | 500,000 | 750,000 | 1,000,000 |
| Median (s) | 0.359 | 0.546 | 0.668 | 0.953 | 1.313 | 1.770 |
| Weak scaling efficiency | 1.00 | 0.66 | 0.54 | 0.38 | 0.27 | 0.20 |

![Weak scaling](graphs/experiment_4_weak_scaling.png)

Perfect weak scaling would keep the time at
0.36 s. The work per worker stays the same, but the
total data grows from about 5 MB, which fits in the
cache, to 84 MB, which does not. The cache and the
memory bandwidth are shared by all cores and do not
grow with the workers. One machine cannot weak-scale
a memory-bound program the way a cluster, where each
worker brings its own memory, could.

### Experiment 5: Amdahl's law (serial grid, 1,000,000 agents)

| Workers | Serial | 1 | 2 | 4 | 8 | 12 | 16 |
|---|---|---|---|---|---|---|---|
| Median (s) | 11.416 | 12.462 | 6.956 | 4.926 | 2.969 | 2.686 | 2.553 |
| Absolute speed-up | 1.00 | 0.92 | 1.64 | 2.32 | 3.84 | 4.25 | 4.47 |
| Relative speed-up | | 1.00 | 1.79 | 2.53 | 4.20 | 4.64 | 4.88 |

![Amdahl's law](graphs/experiment_5_amdahl.png)

With one worker building the grid while the others
wait, the speed-up levels off at about 4.5x,
against 6.6x with the parallel grid. Here the
Karp-Flatt metric settles at a steady 0.13 to 0.15
from 8 workers on, which is what a fixed serial
fraction looks like. Amdahl's law with a serial
fraction of 0.15 predicts 1 / (0.15 + 0.85 / 16) =
4.9x at 16 workers; we measured 4.88x. No number of
workers could pass 1 / 0.15, about 6.7x. Building
the grid in parallel removes that limit.

Experiment 5's runs varied more (1 worker: 11.3 to
15.2 s), so comparisons between experiments 1 and 5
include some noise between sessions.

### Experiment 6: naive versus optimised serial

| Agents | 500 | 2,000 | 5,000 |
|---|---|---|---|
| Grid (s) | 0.0026 | 0.0102 | 0.0255 |
| Naive (s) | 0.0208 | 0.3198 | 2.0559 |
| Grid speed-up | 8.1x | 31.3x | 80.7x |

![Naive versus grid](graphs/experiment_6_algorithm.png)

The naive version grows with the square of the
population: 4 times the agents took 15.4 times as
long, and 2.5 times the agents took 6.4 times as
long. The grid version grows in line with the
population. At 5,000 agents the better algorithm
already gives 81x, while parallelism gives at most
6.6x on this machine. Both are needed to make
1,000,000 agents practical.

### Summary

- On 1,000,000 agents the parallel version is 3.9x
  faster than serial on 4 workers and 6.6x on 14,
  with identical results.
- Its limits are memory bandwidth and the cache,
  only 8 physical cores, and a fixed cost of 7
  barriers per step, which dominates for small
  populations.
- Making part of each step serial caps the
  speed-up exactly as Amdahl's law predicts.
- The grid algorithm matters more than parallelism,
  and the two together give the best result.

Limitations: the benchmarks ran on a laptop inside
a virtual machine (WSL 2), with one seed, and in a
fixed order (serial first, then 1 to 16 workers),
so heat or background load could affect later
runs.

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
| LICENSE.md | MIT licence |
| docs/API.md | Code documentation: every package, type and function, generated from the code comments with go doc |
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
- [x] Complete full benchmark experiments
- [x] Analyse final performance results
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
