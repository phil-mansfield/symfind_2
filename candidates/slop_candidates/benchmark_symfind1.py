# AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Benchmark Python Subfind plus fixed-center tree unbinding, without plots.

This is a workload approximation, not the full Symfind-1 pipeline. Optional
Go candidates can join the same snapshot stream for shared-I/O comparisons.
"""
import argparse
import hashlib
import importlib.util
from pathlib import Path
import sys

import numpy as np

import driver
import wrapper


NAME = "Symfind-1-approx"
DEFAULT_SUBFIND_PATH = (Path(__file__).resolve().parents[2] /
                        "symphony_pipeline" / "subfind.py")


def load_subfind(path):
    path = Path(path).resolve()
    spec = importlib.util.spec_from_file_location("benchmark_subfind", path)
    if spec is None or spec.loader is None:
        raise ValueError("cannot import Subfind source: %s" % path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class SymfindApprox:
    def __init__(self, subfind, source_description, continue_errors=False):
        self.subfind = subfind
        self.source_description = source_description
        self.branches = {}
        # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        self.continue_errors = continue_errors

    def plots_enabled(self, name):
        return name != NAME

    def history_enabled(self, name):
        return name != NAME

    def continue_on_error(self, name):
        return name == NAME and self.continue_errors
    # AI-GENERATED-END

    def workload_description(self, name):
        if name != NAME:
            return "Go candidate calls"
        return ("Python subfind.subfind + core voting + shared Go fixed-center "
                "tree unbinding; no tidal profiles, second Rockstar unbinding, "
                "catalogue writing, or postprocessing. Source: " +
                self.source_description)

    def init_candidate(self, name, sub, snap, cores, data):
        if name != NAME:
            return driver.init_candidate(name, sub, snap, cores, data)
        cfg = {"mp": data.param["mp"] / data.param["h100"],
               "eps": data.param["eps"] / data.param["h100"],
               "SPHNeighbors": 16, "VotingCoreParticles": 32}
        cfg.update(getattr(data, "candidate_config", {}).get(name, {}))
        if (not isinstance(cfg["SPHNeighbors"], int) or
                cfg["SPHNeighbors"] < 2 or
                not isinstance(cfg["VotingCoreParticles"], int) or
                cfg["VotingCoreParticles"] < 1):
            raise ValueError("Subfind requires integer SPHNeighbors >= 2 and VotingCoreParticles >= 1")
        self.branches[int(sub)] = (
            cfg, np.asarray(cores[:cfg["VotingCoreParticles"]], dtype=np.int64).copy())
        wrapper.InitCandidate("InputCenter", int(sub), cfg,
                              np.empty(0, dtype=np.int64))

    def run_candidate(self, name, sub, p, snap, data):
        if name != NAME:
            return driver.run_candidate(name, sub, p, snap, data)
        cfg, cores = self.branches[int(sub)]
        empty = dict(x=np.zeros(3), v=np.zeros(3), m=0., r50=0.,
                     is_merged=False, ok=False, names=[], particles=[])
        smooth = p["smooth"]
        ids = p["id"][smooth]
        index = {int(id): i for i, id in enumerate(ids)}
        if (len(ids) < 2 or len(cores) == 0 or
                len(set(cores)) != len(cores) or
                any(int(id) not in index for id in cores)):
            return driver.to_result_dtype(snap, empty)
        x = np.asarray(p["x"][smooth], dtype=np.float64)
        v = np.asarray(p["v"][smooth], dtype=np.float64)
        xp, vp, _, owner, _ = self.subfind.subfind(
            x, v, float(cfg["mp"]), k=cfg["SPHNeighbors"])
        votes = owner[[index[int(id)] for id in cores]]
        if np.any(votes < 0):
            return driver.to_result_dtype(snap, empty)
        peak = int(np.argmax(np.bincount(votes)))
        particles = {field: p[field] for field in ("x", "v", "id", "smooth")}
        result = wrapper.RunCandidate("InputCenter", int(sub), {
            "a": float(data.a[snap]), "CenterX": xp[peak],
            "CenterV": vp[peak], "HostX": data.rs["x"][0, snap],
        }, particles)
        return driver.to_result_dtype(snap, result)

    def delete_candidate(self, name, sub):
        if name != NAME:
            return driver.delete_candidate(name, sub)
        wrapper.DeleteCandidate("InputCenter", int(sub))
        del self.branches[int(sub)]


def main(argv=None):
    parser = argparse.ArgumentParser(add_help=False, allow_abbrev=False)
    parser.add_argument("--subfind-path", type=Path, default=DEFAULT_SUBFIND_PATH)
    # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    parser.add_argument("--variant-plots", action="store_true")
    parser.add_argument("--continue-reference-errors", action="store_true")
    # AI-GENERATED-END
    own, remaining = parser.parse_known_args(sys.argv[1:] if argv is None else argv)
    # The reference is the standalone default; explicit comma-separated names
    # can include ordinary variants to share the same input reads.
    has_candidate = any(arg == "--candidate" or arg.startswith("--candidate=")
                        for arg in remaining)
    if not has_candidate:
        remaining = ["--candidate", NAME] + remaining
    args = driver.parse_args(remaining, validate_candidates=False)
    args.no_plots = getattr(args, "no_plots", False) or not own.variant_plots
    # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    if not args.no_plots:
        driver.palette.configure(True)
    # AI-GENERATED-END
    for name in driver.candidate_names(args.candidate):
        if name != NAME and not driver.valid_candidate(name):
            raise SystemExit("unknown candidate: " + name)
    source = own.subfind_path.resolve()
    digest = hashlib.sha256(source.read_bytes()).hexdigest()
    backend = SymfindApprox(load_subfind(source), "%s sha256=%s" % (source, digest),
                           continue_errors=own.continue_reference_errors)
    for suite in driver.ALL_SUITES:
        if args.suite and suite != args.suite:
            continue
        for host in range(driver.symlib.n_hosts(suite)):
            if args.host != -1 and args.host != host:
                continue
            driver.run_host(args, suite, host, backend=backend)


if __name__ == "__main__":
    main()
# AI-GENERATED-END
