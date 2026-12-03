"""Draws the performance graphs from benchmark.py's results.

It reads summary_results_all.csv if all six experiments were run in
one go, or else every summary_results_<n>.csv from experiments run one
at a time. Graphs for experiments that have no results yet are skipped.

    python graphs.py --quick   # graphs from quick_results/
    python graphs.py           # graphs from results/
"""

import csv
import argparse
from pathlib import Path
import matplotlib.pyplot as plt

# Select quick or final benchmark results
parser = argparse.ArgumentParser()
parser.add_argument("--quick", action="store_true")
args = parser.parse_args()

INPUT = Path("quick_results" if args.quick else "results")
OUTPUT = Path("quick_graphs" if args.quick else "graphs")

OUTPUT.mkdir(exist_ok=True)


# Read the benchmark summary rows
def load_rows():

    combined = INPUT / "summary_results_all.csv"

    if combined.exists():
        files = [combined]
    else:
        files = sorted(INPUT.glob("summary_results_[1-6].csv"))

    if not files:
        raise SystemExit(
            f"No summary results found in {INPUT}/. "
            "Run benchmark.py first."
        )

    rows = []

    for path in files:
        with open(path, newline="") as file:
            rows.extend(csv.DictReader(file))

    print("Reading: " + ", ".join(path.name for path in files))

    return rows


rows = load_rows()

plt.rcParams.update({
    "figure.figsize": (10, 6),
    "font.size": 11,
    "axes.grid": True,
    "grid.alpha": 0.3
})


# Save and close a graph
def save_graph(filename, title, xlabel, ylabel):

    if args.quick:
        title += " (Trial Results)"

    plt.title(title)
    plt.xlabel(xlabel)
    plt.ylabel(ylabel)
    plt.legend()
    plt.tight_layout()

    plt.savefig(
        OUTPUT / filename,
        dpi=300,
        bbox_inches="tight"
    )

    plt.close()

    print(f"Created: {filename}")


# Retrieve rows for an experiment
def get_experiment(number):

    return [
        row for row in rows
        if int(row["experiment"]) == number
    ]


# Retrieve parallel results for one population
def get_parallel(number, agents=None):

    data = [
        row for row in get_experiment(number)
        if row["mode"] == "parallel"
        and (
            agents is None
            or int(row["agents"]) == agents
        )
    ]

    return sorted(
        data,
        key=lambda row: int(row["workers"])
    )


# Note an experiment whose results aren't there yet
def skip(number, reason="no results yet"):

    print(f"Skipped experiment {number}: {reason}")


# Generate strong scaling graphs
# Experiments 1, 2 and 3
def strong_scaling_graphs(number, agents):

    data = get_parallel(number, agents)

    serial = next(
        row for row in get_experiment(number)
        if row["mode"] == "serial"
        and int(row["agents"]) == agents
    )

    workers = [int(row["workers"]) for row in data]

    times = [float(row["median"]) for row in data]

    minimum = [float(row["min"]) for row in data]
    maximum = [float(row["max"]) for row in data]

    absolute = [
        float(row["absolute_speedup"])
        for row in data
    ]

    relative = [
        float(row["relative_speedup"])
        for row in data
    ]

    absolute_efficiency = [
        float(row["absolute_efficiency"]) * 100
        for row in data
    ]

    relative_efficiency = [
        float(row["relative_efficiency"]) * 100
        for row in data
    ]

    prefix = f"experiment_{number}_{agents}"

    # Graph 1: Execution time, with bars from the fastest to the
    # slowest run
    plt.figure()

    plt.errorbar(
        workers,
        times,
        yerr=[
            [t - m for t, m in zip(times, minimum)],
            [m - t for t, m in zip(times, maximum)]
        ],
        marker="o",
        capsize=4,
        label="Parallel median"
    )

    plt.axhline(
        float(serial["median"]),
        linestyle="--",
        label="Serial median"
    )

    plt.xticks(workers)

    save_graph(
        f"{prefix}_time.png",
        f"Execution Time - {agents:,} Agents",
        "Number of Workers",
        "Execution Time (seconds)"
    )

    # Graph 2: Relative and absolute speed-up
    plt.figure()

    plt.plot(
        workers, absolute,
        marker="o",
        label="Absolute Speed-up"
    )

    plt.plot(
        workers, relative,
        marker="s",
        label="Relative Speed-up"
    )

    plt.plot(
        workers, workers,
        linestyle="--",
        label="Ideal Speed-up"
    )

    plt.xticks(workers)

    save_graph(
        f"{prefix}_speedup.png",
        f"Speed-up - {agents:,} Agents",
        "Number of Workers",
        "Speed-up"
    )

    # Graph 3: Efficiency
    plt.figure()

    plt.plot(
        workers, absolute_efficiency,
        marker="o",
        label="Absolute Efficiency"
    )

    plt.plot(
        workers, relative_efficiency,
        marker="s",
        label="Relative Efficiency"
    )

    plt.axhline(
        100,
        linestyle="--",
        label="Ideal Efficiency"
    )

    plt.xticks(workers)

    save_graph(
        f"{prefix}_efficiency.png",
        f"Efficiency - {agents:,} Agents",
        "Number of Workers",
        "Efficiency (%)"
    )


# Experiment 4: Weak scaling
def weak_scaling_graphs():

    data = get_parallel(4)

    workers = [int(row["workers"]) for row in data]
    times = [float(row["median"]) for row in data]

    plt.figure()

    plt.plot(
        workers, times,
        marker="o",
        label="Measured Execution Time"
    )

    plt.axhline(
        times[0],
        linestyle="--",
        label="Ideal Weak Scaling"
    )

    plt.xticks(workers)

    save_graph(
        "experiment_4_weak_scaling.png",
        "Weak Scaling - Constant Work per Worker",
        "Number of Workers",
        "Execution Time (seconds)"
    )

    # Weak scaling efficiency
    efficiency = [
        float(row["weak_scaling_efficiency"]) * 100
        for row in data
    ]

    plt.figure()

    plt.plot(
        workers, efficiency,
        marker="o",
        label="Weak Scaling Efficiency"
    )

    plt.axhline(
        100,
        linestyle="--",
        label="Ideal Efficiency"
    )

    plt.xticks(workers)

    save_graph(
        "experiment_4_efficiency.png",
        "Weak Scaling Efficiency",
        "Number of Workers",
        "Efficiency (%)"
    )


# Experiment 5: Amdahl's law
# Compares experiment 5 (serial grid) with experiment 1 (normal
# parallel version), which use the same population
def amdahl_graph():

    normal = get_parallel(1)
    serial_grid = get_parallel(5)

    workers = [int(row["workers"]) for row in normal]

    # Use the same serial baseline for a fair comparison
    serial_time = next(
        float(row["median"])
        for row in get_experiment(1)
        if row["mode"] == "serial"
    )

    normal_speedup = [
        serial_time / float(row["median"])
        for row in normal
    ]

    grid_speedup = [
        serial_time / float(row["median"])
        for row in serial_grid
    ]

    plt.figure()

    plt.plot(
        workers, normal_speedup,
        marker="o",
        label="Normal Parallel Version"
    )

    plt.plot(
        workers, grid_speedup,
        marker="s",
        label="Parallel with Serial Grid"
    )

    plt.plot(
        workers, workers,
        linestyle="--",
        label="Ideal Speed-up"
    )

    plt.xticks(workers)

    save_graph(
        "experiment_5_amdahl.png",
        "Amdahl's Law - Effect of a Serial Bottleneck",
        "Number of Workers",
        "Absolute Speed-up"
    )


# Experiment 6: Algorithm comparison
def algorithm_graph():

    data = get_experiment(6)

    populations = sorted({
        int(row["agents"])
        for row in data
    })

    serial_times = []
    naive_times = []

    for agents in populations:

        serial_times.append(next(
            float(row["median"])
            for row in data
            if int(row["agents"]) == agents
            and row["mode"] == "serial"
        ))

        naive_times.append(next(
            float(row["median"])
            for row in data
            if int(row["agents"]) == agents
            and row["mode"] == "naive"
        ))

    plt.figure()

    positions = list(range(len(populations)))
    width = 0.35

    plt.bar(
        [x - width / 2 for x in positions],
        serial_times,
        width=width,
        label="Optimised Serial"
    )

    plt.bar(
        [x + width / 2 for x in positions],
        naive_times,
        width=width,
        label="Naive Algorithm"
    )

    plt.xticks(positions, populations)

    # The naive times are many times larger, so a log scale keeps the
    # optimised bars visible. Starting the axis well below the smallest
    # bar stops that bar from looking like a thin line.
    plt.yscale("log")
    plt.ylim(bottom=min(serial_times) / 4)

    save_graph(
        "experiment_6_algorithm.png",
        "Naive vs Optimised Serial Algorithm",
        "Number of Agents",
        "Execution Time (seconds, log scale)"
    )


# Experiments 1, 2 and 3
for number in [1, 2, 3]:

    populations = sorted({
        int(row["agents"])
        for row in get_experiment(number)
    })

    if not populations:
        skip(number)

    for agents in populations:
        strong_scaling_graphs(number, agents)

if get_parallel(4):
    weak_scaling_graphs()
else:
    skip(4)

if get_parallel(5) and get_parallel(1):
    amdahl_graph()
else:
    skip(5, "needs the results of experiments 1 and 5")

if get_experiment(6):
    algorithm_graph()
else:
    skip(6)

print("\nAll graphs generated successfully!")
print(f"Graphs saved in: {OUTPUT}")
