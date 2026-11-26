""" driver.py generates a large set of qualitative plots for a given
suite, halo, and candidate subhalo finder.
"""

import argparse
import copy
import json
import traceback
from pathlib import Path
from time import perf_counter

from benchmark import Benchmark, InputTiming

import matplotlib.pyplot as plt
import numpy as np
import plot
import wrapper
import palette

import symlib

BASE_DIR = "/Users/phil/data/ZoomIns"
#ALL_SUITES = ["SymphonyLMC", "SymphonyMilkyWay", "MWest", "SymphonyMilkyWayHR", "SymphonyGroup", "SymphonyLCluster"]
ALL_SUITES = ["MWest"] # Only one loaded on test machine
# On the test machine only host 0 is downloaded

# Minmum and maximum n_peak used when selecting all subhaloes.
NPEAK_MIN = 3e3
NPEAK_MAX = np.inf

# AI-GENERATED-BEGIN: v=1; task="add spherical tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
TRACKING_VARIANTS = ("Variant-A", "Variant-C", "Variant-D", "Variant-E",
                     "Variant-F", "Variant-CS", "Variant-FS")
# AI-GENERATED-END

# AI-GENERATED-BEGIN: v=1; task="accumulate candidate plots"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
HALO_DTYPE = np.dtype([
    ("snap", "i4"), ("x", "f8", 3), ("v", "f8", 3),
    ("m", "f8"), ("r50", "f8"),
    ("is_merged", "?"), ("ok", "?"),
    ("names", object), ("particles", object),
])
# AI-GENERATED-END

def main(argv=None):
    palette.configure(True)

    args = parse_args(argv)
    target_suite, host = args.suite, args.host
    for suite in ALL_SUITES:
        if suite != target_suite and target_suite != "": continue

        for i_host in range(symlib.n_hosts(suite)):
            if i_host != host and host != -1: continue
            run_host(args, suite, i_host)

class Data:
    def __init__(self):
        self.sim_dir, self.a, self.n_snap, self.n_sub = None, None, None, None
        self.rs, self.sf, self.hist = None, None, None

def run_host(args, suite, i_host, backend=None):
    # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    run_start = perf_counter()
    io = InputTiming()
    init_fn = init_candidate if backend is None else backend.init_candidate
    find_fn = run_candidate if backend is None else backend.run_candidate
    delete_fn = delete_candidate if backend is None else backend.delete_candidate
    input_start = perf_counter()
    # AI-GENERATED-END
    # Store all the general simulation data that the plots might need.
    data = Data()
    data.candidate = args.candidate
    data.sim_dir = symlib.get_host_directory(args.base_dir, suite, i_host)
    data.a = symlib.scale_factors(data.sim_dir)
    data.n_snap = len(data.a)
    data.rs, data.hist = symlib.read_rockstar(data.sim_dir)
    data.sf, _ = symlib.read_symfind(data.sim_dir)
    data.n_sub = len(data.rs)
    data.param = symlib.simulation_parameters(suite)
    # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    io.setup_seconds += perf_counter() - input_start
    # AI-GENERATED-END
    # AI-GENERATED-BEGIN: v=1; task="stream multiple tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    config_path = getattr(args, "config", None)
    data.candidate_config = (json.loads(Path(config_path).read_text())
                             if config_path else {})
    # AI-GENERATED-END

    # AI-GENERATED-BEGIN: v=1; task="stream candidate particle projections"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    data.output_dir = (Path(args.plots_dir) / args.candidate / suite /
                       f"h{i_host:02d}")
    data.suffix = "%s_%s_h%02d" % (args.candidate, suite, i_host)
    # AI-GENERATED-END

    # Select target subhaloes
    npeak = data.hist["mpeak_pre"] / (data.param["mp"]/data.param["h100"])
    # AI-GENERATED-BEGIN: v=1; task="select comma-separated fiducial subhaloes"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    minimum = getattr(args, "npeak_min", NPEAK_MIN)
    targets = select_targets(npeak, args.sub, minimum)
    # AI-GENERATED-END
    if args.sub != -1:
        print("Running on suite %s, host %d, subs %s (npeak = %s)" %
              (suite, i_host, targets, npeak[targets]))
    else:
        print("Running on suite %s, host %d, %d selected subhaloes (npeak > %g)" %
              (suite, i_host, len(targets), minimum))
    # AI-GENERATED-END

    # AI-GENERATED-BEGIN: v=1; task="repair per-host plot driver"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    data.targets = np.asarray(targets, dtype=int)
    # AI-GENERATED-END

    # Generate particles and cores. Mock them if the user asked for it.
    if args.mock_particles:
        p, cores = mock_particles(data.n_sub, 1000, 32)
    else:
        # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        input_start = perf_counter()
        part = symlib.Particles(data.sim_dir)
        io.setup_seconds += perf_counter() - input_start
        p = io.read(part, data.n_snap-1, mode="smooth")
        input_start = perf_counter()
        # AI-GENERATED-END
        idx = part.core_indices(mode="smooth")
        # AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        cores = []
        for i in range(len(p)):
            ids = np.full(len(idx[i]), -1, dtype=np.int64)
            valid = idx[i] >= 0
            ids[valid] = p[i]["id"][idx[i][valid]]
            cores.append(ids)
        # AI-GENERATED-END
        # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        io.setup_seconds += perf_counter() - input_start
        # AI-GENERATED-END

    # AI-GENERATED-BEGIN: v=1; task="stream multiple tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    runs = []
    for name in candidate_names(args.candidate):
        variant_data = copy.copy(data)
        variant_data.candidate = name
        variant_data.output_dir = (Path(args.plots_dir) / name / suite /
                                   f"h{i_host:02d}")
        variant_data.suffix = "%s_%s_h%02d" % (name, suite, i_host)
        # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        workload = ("Go candidate calls" if backend is None
                    else backend.workload_description(name))
        variant_data.benchmark = Benchmark(name, targets, workload)
        # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        variant_data.make_plots = (not getattr(args, "no_plots", False) and
                                  (backend is None or backend.plots_enabled(name)))
        variant_data.save_history = (backend is None or backend.history_enabled(name))
        # AI-GENERATED-END
        # AI-GENERATED-END
        plots = [None]*data.n_sub
        for i_sub in targets:
            # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
            plot_start = perf_counter()
            plots[i_sub] = ([] if not variant_data.make_plots else
                           plot.init_subhalo_plots(variant_data, i_sub))
            if plots[i_sub]:
                variant_data.benchmark.plot_seconds += perf_counter() - plot_start
            # AI-GENERATED-END
            snap = data.hist["first_infall_snap"][i_sub]
            # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
            init_start = perf_counter()
            init_fn(name, i_sub, snap, cores[i_sub], variant_data)
            variant_data.benchmark.initialization[int(i_sub)] = (
                perf_counter() - init_start)
            # AI-GENERATED-END
        haloes = np.zeros((data.n_sub, data.n_snap), dtype=HALO_DTYPE)
        runs.append((variant_data, plots, haloes))

    try:
        for snap in range(data.n_snap):
            active = [i_sub for i_sub in targets
                      if data.hist["first_infall_snap"][i_sub] <= snap]
            if len(active) == 0:
                continue
            if snap % 10 == 0:
                print("Snap %3d" % snap)
            # All variants consume this same read of the current snapshot.
            if not args.mock_particles:
                p = io.read(part, snap, mode="current")
            for i_sub in active:
                for variant_data, plots, haloes in runs:
                    # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
                    compute_start = perf_counter()
                    # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
                    try:
                        res = find_fn(variant_data.candidate, i_sub,
                                      p[i_sub], snap, variant_data)
                    except Exception:
                        if backend is None or not backend.continue_on_error(
                                variant_data.candidate):
                            raise
                        elapsed = perf_counter() - compute_start
                        variant_data.benchmark.record_failure(
                            i_sub, snap, elapsed, len(p[i_sub]),
                            traceback.format_exc(), variant_data.output_dir,
                            variant_data.suffix)
                        print("Recorded failure: %s halo %d snapshot %d" %
                              (variant_data.candidate, i_sub, snap), flush=True)
                        continue
                    # AI-GENERATED-END
                    elapsed = perf_counter() - compute_start
                    variant_data.benchmark.record(
                        i_sub, elapsed, len(p[i_sub]), res)
                    # AI-GENERATED-END
                    haloes[i_sub, snap] = res
                    # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
                    plot_start = perf_counter()
                    for plotter in plots[i_sub]:
                        plotter.update(snap, p, res)
                    if plots[i_sub]:
                        variant_data.benchmark.plot_seconds += (
                            perf_counter() - plot_start)
                    # AI-GENERATED-END
                    haloes["names"][i_sub, snap] = None
                    haloes["particles"][i_sub, snap] = None

        for variant_data, plots, haloes in runs:
            for i_sub in targets:
                # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
                if not variant_data.make_plots and not variant_data.save_history:
                    continue
                # AI-GENERATED-END
                output_dir = variant_data.output_dir / f"s{i_sub:04d}"
                output_dir.mkdir(parents=True, exist_ok=True)
                suffix = "%s_s%04d" % (variant_data.suffix, i_sub)
                # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
                plot_start = perf_counter()
                for plotter in plots[i_sub]:
                    plotter.finish(haloes, variant_data, output_dir, suffix)
                if plots[i_sub]:
                    variant_data.benchmark.plot_seconds += perf_counter() - plot_start
                output_start = perf_counter()
                # AI-GENERATED-END
                # Save scalar histories so comparisons can be replotted
                # without reading simulation particles again.
                fields = [name for name in HALO_DTYPE.names
                          if name not in ("names", "particles")]
                if variant_data.save_history:
                    np.savez(output_dir / ("history_%s.npz" % suffix),
                             **{name: haloes[name][i_sub] for name in fields})
                # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
                variant_data.benchmark.output_seconds += perf_counter() - output_start
                # AI-GENERATED-END
            if args.sub == -1 and variant_data.make_plots:
                plot_start = perf_counter()
                variant_data.output_dir.mkdir(parents=True, exist_ok=True)
                for plotter in plot.init_host_plots(variant_data):
                    plotter.finish(haloes, variant_data,
                                   variant_data.output_dir, variant_data.suffix)
                variant_data.benchmark.plot_seconds += perf_counter() - plot_start
        # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        run_seconds = perf_counter() - run_start
        for variant_data, _, _ in runs:
            path = variant_data.benchmark.write(
                variant_data.output_dir, variant_data.suffix,
                io, run_seconds, candidate_names(args.candidate))
            print("Benchmark: %s" % path)
        # AI-GENERATED-END
    finally:
        for variant_data, _, _ in runs:
            for i_sub in targets:
                delete_fn(variant_data.candidate, i_sub)
    # AI-GENERATED-END


# AI-GENERATED-BEGIN: v=1; task="stream multiple tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
def candidate_names(value):
    """Accept one name or a comma-separated list without duplicate runs."""
    names = [name.strip() for name in value.split(",")]
    if not all(names) or len(names) != len(set(names)):
        raise ValueError("--candidate requires distinct nonempty names")
    return names
# AI-GENERATED-END


# AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
def select_targets(npeak, subs, minimum):
    """Select explicit indices or all subhaloes strictly above minimum."""
    if subs != -1:
        if any(sub <= 0 or sub >= len(npeak) for sub in subs):
            raise ValueError("--sub indices must be between 1 and %d" %
                             (len(npeak) - 1))
        return subs
    targets = np.flatnonzero((npeak > minimum) & (npeak <= NPEAK_MAX))
    return targets[targets > 0]
# AI-GENERATED-END


# AI-GENERATED-BEGIN: v=1; task="select comma-separated fiducial subhaloes"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
def parse_subs(value):
    """Parse explicit subhalo indices or -1 for all eligible subhaloes."""
    try:
        subs = [int(item.strip()) for item in value.split(",")]
    except ValueError:
        raise argparse.ArgumentTypeError(
            "--sub requires comma-separated integer indices") from None
    if subs == [-1]:
        return -1
    if any(i <= 0 for i in subs):
        raise argparse.ArgumentTypeError(
            "--sub requires positive indices, or -1 by itself")
    if len(subs) != len(set(subs)):
        raise argparse.ArgumentTypeError("--sub indices must be distinct")
    return subs
# AI-GENERATED-END


def parse_args(argv=None, validate_candidates=True):
    # AI-GENERATED-BEGIN: v=1; task="run TestCandidate with mock particles"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    """Parse driver options and validate the selected Candidate."""
    parser = argparse.ArgumentParser()
    _ = parser.add_argument("--suite", default="MWest")
    _ = parser.add_argument("--host", type=int, default=0)
    _ = parser.add_argument("--candidate", default="TestCandidate",
                            help="one candidate or comma-separated names")
    # AI-GENERATED-BEGIN: v=1; task="select comma-separated fiducial subhaloes"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    _ = parser.add_argument(
        "--sub", type=parse_subs, default="12,17,20,25,26,37,39",
        help="comma-separated subhalo indices; -1 selects all eligible subs")
    # AI-GENERATED-END
    _ = parser.add_argument("--base-dir", default=BASE_DIR)
    _ = parser.add_argument("--library", help="path to the built Candidate library")
    _ = parser.add_argument("--plots-dir", default="plots")
    _ = parser.add_argument("--mock-particles", action="store_true")
    # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    _ = parser.add_argument("--npeak-min", type=float, default=NPEAK_MIN,
                            help="strict lower mpeak_pre/mp bound for --sub=-1")
    # AI-GENERATED-END
    # AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    _ = parser.add_argument("--no-plots", action="store_true",
                            help="benchmark and save histories without plotting")
    # AI-GENERATED-END
    # AI-GENERATED-BEGIN: v=1; task="stream multiple tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    _ = parser.add_argument("--config",
                            help="JSON mapping candidate names to init parameters")
    # AI-GENERATED-END
    args = parser.parse_args(argv)

    if args.suite and args.suite not in ALL_SUITES:
        parser.error("suite is not in ALL_SUITES")
    if args.host < -1:
        parser.error("host must be -1 or a suite index")
    # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    if not np.isfinite(args.npeak_min) or args.npeak_min < 0:
        parser.error("npeak-min must be finite and nonnegative")
    # AI-GENERATED-END

    wrapper.load_library(args.library)
    # AI-GENERATED-BEGIN: v=1; task="stream multiple tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    try:
        names = candidate_names(args.candidate)
    except ValueError as err:
        parser.error(str(err))
    for name in names:
        if validate_candidates and not valid_candidate(name):
            parser.error("candidate is not registered in the Go library: " + name)
    # AI-GENERATED-END

    return args
    # AI-GENERATED-END

def mock_particles(n_sub, n_part, n_core):
    # AI-GENERATED-BEGIN: v=1; task="run TestCandidate with mock particles"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    """Return symlib-shaped particle arrays and per-subhalo core IDs."""
    p = []
    cores = []
    ids = np.arange(n_part, dtype=np.int32)
    for i_sub in range(n_sub):
        part = np.zeros(n_part, dtype=symlib.PARTICLE_DTYPE)
        part["id"] = i_sub*n_part + ids
        part["ok"] = True
        part["smooth"] = True
        p.append(part)
        cores.append(part["id"][:n_core].astype(np.int64))
    return p, cores
    # AI-GENERATED-END


def init_candidate(candidate, i_sub, snap, cores, data):
    # AI-GENERATED-BEGIN: v=1; task="run TestCandidate with mock particles"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
    """Initialize one Candidate using its infall core IDs."""

    if candidate == "TestCandidate":
        cfg = {"Increment": 1.0}
    elif candidate == "CoreMean":
        cfg = {}
    # AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    elif candidate in TRACKING_VARIANTS:
        cfg = {
            "mp": data.param["mp"] / data.param["h100"],
            "eps": data.param["eps"] / data.param["h100"],
        }
    # AI-GENERATED-END
    # AI-GENERATED-BEGIN: v=1; task="configure VariantB driver inputs"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    elif candidate == "Variant-B":
        rs = data.rs[i_sub]
        cfg = {
            "RockstarX": rs["x"].astype(np.float64).reshape(-1),
            "RockstarV": rs["v"].astype(np.float64).reshape(-1),
            "RockstarOk": rs["ok"],
            "mp": data.param["mp"] / data.param["h100"],
            "eps": data.param["eps"] / data.param["h100"],
        }
    # AI-GENERATED-END
    else:
        raise ValueError("no initialization configured for " + candidate)

    # AI-GENERATED-BEGIN: v=1; task="stream multiple tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    cfg.update(getattr(data, "candidate_config", {}).get(candidate, {}))
    # AI-GENERATED-END
    wrapper.InitCandidate(candidate, i_sub, cfg, cores)
    # AI-GENERATED-END


def run_candidate(candidate, i_sub, p, snap, data):
    # AI-GENERATED-BEGIN: v=1; task="run TestCandidate with mock particles"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
    """Run one snapshot and return a structured Candidate result."""

    particles = {field: p[field] for field in ("x", "v", "id", "smooth")}

    if candidate == "TestCandidate":
        cfg = {"Increment": 1.0}
    elif candidate == "CoreMean":
        cfg = {}
    # AI-GENERATED-BEGIN: v=1; task="configure VariantB driver inputs"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    elif candidate in TRACKING_VARIANTS + ("Variant-B",):
        cfg = {"snap": snap, "a": float(data.a[snap])}
    # AI-GENERATED-END
    else:
        raise ValueError("no run configured for " + candidate)

    # AI-GENERATED-BEGIN: v=1; task="add VariantA snapshot merger detection"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    if candidate in TRACKING_VARIANTS:
        cfg["HostX"] = data.rs["x"][0, snap].astype(np.float64)
    # AI-GENERATED-END

    return to_result_dtype(
        snap, wrapper.RunCandidate(candidate, i_sub, cfg, particles))
    # AI-GENERATED-END

def delete_candidate(candidate, i_sub):
    """Release one Candidate instance from the Go registry."""
    wrapper.DeleteCandidate(candidate, i_sub)

def valid_candidate(candidate):
    """Return whether the Go library registers this Candidate."""
    return wrapper.ValidCandidate(candidate)

def to_result_dtype(snap, result):
    # AI-GENERATED-BEGIN: v=1; task="restore structured candidate result"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
    """Convert a wrapper result dict to one RESULT_DTYPE scalar."""
    row = np.empty(1, dtype=HALO_DTYPE)
    row["snap"][0] = snap
    for field, value in result.items():
        row[field][0] = value
    return row[0]
    # AI-GENERATED-END

if __name__ == "__main__": main()
