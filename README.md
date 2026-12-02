# Contagion – Concurrent Disease Simulation

## 1. Licence

Developed for educational purposes as part of the
Concurrent Development module at SETU.

The final software licence is to be agreed by the
project team.

## 2. Authors

- Emma Saliu
- Nikolozi Gagua
- 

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

Infected agents recover after 50 simulation steps.

The project compares three implementations:

- Serial: An optimised sequential implementation.
- Parallel: A concurrent implementation that
  distributes work across multiple workers.
- Naive: An all-pairs implementation used to
  demonstrate the impact of algorithm optimisation.

The main objective is to investigate how concurrency
affects execution time, scalability and efficiency
while maintaining simulation correctness.

## 4. Installation and Setup

### Requirements

- Go 1.26 or later
- Git
- Python 3 (for benchmarking)
- Matplotlib (for generating performance graphs)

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

## 5. Simulation Options

| Option | Description | Default |
|---|---|---|
| -mode | serial, parallel or naive | serial |
| -workers | Number of parallel workers | CPU threads |
| -agents | Population size | 500 |
| -steps | Simulation iterations | 500 |
| -start-ill | Initially infected agents | 10 |
| -seed | Random seed | 1 |
| -serial-grid | Enable serial grid processing | Off |
| -gif | Save simulation animation | Off |
| -curve | Save infection curve | Off |

Example:

```bash
./contagion -mode parallel -workers 8 -agents 100000 -steps 100 -start-ill 1000
```

## 6. Visualisation

The simulation supports GIF animations and
SVG infection curves.

```bash
go run . -gif run.gif -curve curve.svg
```

Visualisation is disabled during benchmarking
to avoid introducing rendering overhead.

## 7. Testing and Correctness

Run the correctness tests:

```bash
go test ./sim
```

Run the Go race detector:

```bash
go test -race ./sim
```

The serial and parallel implementations are
designed to produce identical simulation results
when given the same input parameters and seed.

Each simulation generates a fingerprint representing
its final state. Matching fingerprints are used
to verify consistency between implementations.

## 8. Benchmarking

The benchmark.py script automates performance
measurement across six experiments:

1. Main speed-up with 1,000,000 agents.
2. Medium population with 100,000 agents.
3. Small populations and concurrency overhead.
4. Weak scaling.
5. Amdahl's law and serial bottlenecks.
6. Naive versus optimised serial algorithms.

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

Final benchmark measurements must be collected
on the same machine using consistent conditions.

## 9. Performance Graphs

Create a Python virtual environment:

```bash
python3 -m venv .venv
source .venv/bin/activate
```

Install Matplotlib:

```bash
python -m pip install matplotlib
```

Generate preliminary graphs:

```bash
python graphs.py --quick
```

Generate final graphs after completing all
six full benchmark experiments:

```bash
python graphs.py
```

The generated graphs include execution time,
speed-up, efficiency, weak scaling, Amdahl's law
and algorithm comparisons.

## 10. Libraries and Platform Issues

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

Ensure that the installed Go version meets the
project requirements.

## 11. Project Files

| File or Folder | Description |
|---|---|
| main.go | Main entry point and command-line options |
| go.mod | Go module configuration |
| sim/ | Simulation logic and correctness tests |
| render/ | Simulation visualisation |
| benchmark.py | Automated benchmarking script |
| graphs.py | Performance graph generation |
| README.md | Project documentation |
| .gitignore | Files excluded from version control |
| .gitattributes | Git file handling configuration |
| results/ | Final benchmark CSV files |
| graphs/ | Final performance graphs |
| quick_results/ | Preliminary benchmark measurements |
| quick_graphs/ | Preliminary performance graphs |

## 12. To-Do List

- [x] Verify serial and parallel execution
- [x] Run correctness tests
- [x] Run the race detector
- [x] Verify matching simulation fingerprints
- [x] Develop automated benchmarking script
- [x] Test all six benchmark experiments in quick mode
- [x] Develop automated graph generation script
- [ ] Finalise simulation code
- [ ] Complete full benchmark experiments
- [ ] Analyse final performance results
- [ ] Complete project report
- [ ] Prepare for project viva

## 13. References

Simulation 102: Agent-Based Disease Modeling.

https://medium.com/@ln8378/simulation-102-agent-based-disease-modeling-17307f2de2f3

Go Documentation.

https://go.dev/doc/

Matplotlib Documentation.

https://matplotlib.org/stable/