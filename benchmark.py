import argparse
import csv
import subprocess
import statistics
import platform
from pathlib import Path

# Benchmark settings
WORKERS = [1, 2, 4, 6, 8, 10, 12, 14, 16]
SEED = 1

parser = argparse.ArgumentParser()

parser.add_argument(
    "--experiment",
    choices=["all", "1", "2", "3", "4", "5", "6"],
    default="all"
)

parser.add_argument("--quick", action="store_true")

args = parser.parse_args()

RUNS = 2 if args.quick else 10

# Keep test measurements separate from final results
OUTPUT = Path("quick_results" if args.quick else "results")
OUTPUT.mkdir(exist_ok=True)

raw_results = []
summary_results = []
fingerprints = {}


# Execute the Go simulation
def run_simulation(mode, workers, agents,
                   steps, start_ill, serial_grid=False):

    command = [
        "./contagion",
        "-mode", mode,
        "-agents", str(agents),
        "-steps", str(steps),
        "-start-ill", str(start_ill),
        "-seed", str(SEED)
    ]

    if mode == "parallel":
        command.extend(["-workers", str(workers)])

    if serial_grid:
        command.append("-serial-grid")

    result = subprocess.run(
        command,
        capture_output=True,
        text=True,
        check=True
    )

    data = dict(
        item.split("=", 1)
        for item in result.stdout.strip().split()
        if "=" in item
    )

    return data


# Check that matching simulation settings
# produce identical fingerprints
def verify_fingerprint(data, agents, steps, start_ill):

    key = (agents, steps, start_ill, SEED)

    # Obtain a serial reference if one does not exist
    if key not in fingerprints:

        reference = run_simulation(
            "serial", 1, agents, steps, start_ill
        )

        fingerprints[key] = reference["fingerprint"]

    if data["fingerprint"] != fingerprints[key]:

        raise RuntimeError(
            f"Fingerprint mismatch for {key}"
        )


# Run one benchmark configuration
def benchmark(experiment, mode, workers, agents,
              steps, start_ill, serial_grid=False):

    times = []

    print(
        f"\nExperiment {experiment} | "
        f"{mode} | Workers: {workers} | "
        f"Agents: {agents}"
    )

    for run in range(1, RUNS + 1):

        data = run_simulation(
            mode, workers, agents,
            steps, start_ill, serial_grid
        )

        verify_fingerprint(
            data, agents, steps, start_ill
        )

        seconds = float(data["seconds"])

        times.append(seconds)

        raw_results.append({
            "experiment": experiment,
            "mode": mode,
            "workers": workers,
            "agents": agents,
            "steps": steps,
            "start_ill": start_ill,
            "seed": SEED,
            "serial_grid": serial_grid,
            "run": run,
            "seconds": seconds,
            "S": data["S"],
            "I": data["I"],
            "R": data["R"],
            "peak": data["peak"],
            "peak_step": data["peak_step"],
            "fingerprint": data["fingerprint"]
        })

        print(f"Run {run}: {seconds:.6f}s")

    summary = {
        "experiment": experiment,
        "mode": mode,
        "workers": workers,
        "agents": agents,
        "steps": steps,
        "start_ill": start_ill,
        "seed": SEED,
        "serial_grid": serial_grid,
        "runs": RUNS,
        "median": statistics.median(times),
        "min": min(times),
        "max": max(times),
        "absolute_speedup": "",
        "relative_speedup": "",
        "absolute_efficiency": "",
        "relative_efficiency": "",
        "weak_scaling_efficiency": "",
        "algorithm_speedup": ""
    }

    summary_results.append(summary)

    print(f"Median: {summary['median']:.6f}s")

    return summary


# Fixed population scaling experiment
def strong_scaling(experiment, agents, steps,
                   start_ill, serial_grid=False):

    serial = benchmark(
        experiment, "serial", 1,
        agents, steps, start_ill
    )

    parallel = []

    for workers in WORKERS:

        row = benchmark(
            experiment, "parallel", workers,
            agents, steps, start_ill, serial_grid
        )

        parallel.append(row)

    serial_time = serial["median"]
    parallel_one = parallel[0]["median"]

    serial["absolute_speedup"] = 1.0
    serial["absolute_efficiency"] = 1.0

    # Calculate speed-up and efficiency
    for row in parallel:

        time = row["median"]
        workers = row["workers"]

        row["absolute_speedup"] = serial_time / time

        row["relative_speedup"] = parallel_one / time

        row["absolute_efficiency"] = (
            row["absolute_speedup"] / workers
        )

        row["relative_efficiency"] = (
            row["relative_speedup"] / workers
        )


# Experiment 1: Main speed-up
def experiment_one():

    agents = 1000 if args.quick else 1000000

    strong_scaling(
        1, agents, 100, agents // 100
    )


# Experiment 2: Medium population
def experiment_two():

    agents = 1000 if args.quick else 100000

    strong_scaling(
        2, agents, 100, agents // 100
    )


# Experiment 3: Tiny populations
def experiment_three():

    populations = [500, 10000]

    for agents in populations:

        strong_scaling(
            3, agents, 100, agents // 100
        )


# Experiment 4: Weak scaling
# Keep the amount of work per worker constant
def experiment_four():

    agents_per_worker = (
        100 if args.quick else 62500
    )

    baseline = None

    for workers in WORKERS:

        agents = agents_per_worker * workers

        row = benchmark(
            4, "parallel", workers,
            agents, 100, agents // 100
        )

        if baseline is None:
            baseline = row["median"]

        row["weak_scaling_efficiency"] = (
            baseline / row["median"]
        )


# Experiment 5: Amdahl's law
# Enable the serial grid stage
def experiment_five():

    agents = 1000 if args.quick else 1000000

    strong_scaling(
        5, agents, 100,
        agents // 100,
        serial_grid=True
    )


# Experiment 6: Algorithm comparison
def experiment_six():

    populations = (
        [500] if args.quick else [500, 2000, 5000]
    )

    for agents in populations:

        serial = benchmark(
            6, "serial", 1,
            agents, 100, agents // 100
        )

        naive = benchmark(
            6, "naive", 1,
            agents, 100, agents // 100
        )

        naive["algorithm_speedup"] = 1.0

        serial["algorithm_speedup"] = (
            naive["median"] / serial["median"]
        )


# Save benchmark data to CSV
def save_csv(filename, data):

    if not data:
        return

    with open(OUTPUT / filename, "w", newline="") as file:

        writer = csv.DictWriter(
            file,
            fieldnames=data[0].keys()
        )

        writer.writeheader()
        writer.writerows(data)


# Save machine information for the report
def save_system_info():

    go_version = subprocess.check_output(
        ["go", "version"],
        text=True
    ).strip()

    git_commit = subprocess.check_output(
        ["git", "rev-parse", "HEAD"],
        text=True
    ).strip()

    with open(OUTPUT / "system_info.txt", "w") as file:

        file.write(f"OS: {platform.platform()}\n")
        file.write(f"Architecture: {platform.machine()}\n")
        file.write(f"Processor: {platform.processor()}\n")
        file.write(f"Go version: {go_version}\n")
        file.write(f"Git commit: {git_commit}\n")
        file.write(f"Runs per configuration: {RUNS}\n")
        file.write(f"Quick mode: {args.quick}\n")
        file.write("CPU model and RAM: confirm manually\n")


# Select experiments
experiments = {
    "1": experiment_one,
    "2": experiment_two,
    "3": experiment_three,
    "4": experiment_four,
    "5": experiment_five,
    "6": experiment_six
}

# Compile the program once before benchmarking
print("Building Go executable...")

subprocess.run(
    ["go", "build", "-o", "contagion", "."],
    check=True
)

save_system_info()

print("Starting benchmarks...")

if args.quick:
    print("QUICK TEST MODE - NOT FINAL RESULTS")

selected = (
    experiments.keys()
    if args.experiment == "all"
    else [args.experiment]
)

for number in selected:

    experiments[number]()

    # Save after each completed experiment
    suffix = args.experiment

    save_csv(
        f"raw_results_{suffix}.csv",
        raw_results
    )

    save_csv(
        f"summary_results_{suffix}.csv",
        summary_results
    )

print("\nBenchmark completed successfully!")
print("All fingerprints matched.")
print(f"Results saved in: {OUTPUT}")