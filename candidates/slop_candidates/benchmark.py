# AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Shared wall-clock benchmark reports for Go variants and the Python baseline."""
from dataclasses import dataclass
import json
from pathlib import Path
from time import perf_counter


def throughput(particles, seconds):
    return particles / seconds if seconds > 0 else 0.0


@dataclass
class SnapshotTiming:
    seconds: float = 0.0
    particles: int = 0
    snapshots: int = 0
    lost_snapshots: int = 0

    def add(self, seconds, particles, ok):
        self.seconds += seconds
        self.particles += particles
        self.snapshots += 1
        self.lost_snapshots += int(not ok)


class InputTiming:
    def __init__(self):
        self.setup_seconds = 0.0
        self.read_seconds = 0.0
        self.particles = 0
        self.read_calls = 0

    def read(self, reader, snap, mode):
        start = perf_counter()
        parts = reader.read(snap, mode=mode)
        self.read_seconds += perf_counter() - start
        self.particles += sum(len(part) for part in parts if part is not None)
        self.read_calls += 1
        return parts


class Benchmark:
    def __init__(self, name, targets, workload="Go candidate calls"):
        self.name = name
        self.workload = workload
        self.haloes = {int(sub): {False: SnapshotTiming(), True: SnapshotTiming()}
                       for sub in targets}
        self.initialization = {int(sub): 0.0 for sub in targets}
        self.plot_seconds = 0.0
        self.output_seconds = 0.0
        # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        self.failed = {int(sub): SnapshotTiming() for sub in targets}
        self.failures = []
        # AI-GENERATED-END

    def record(self, sub, seconds, particles, result):
        merged = bool(result["is_merged"])
        self.haloes[int(sub)][merged].add(seconds, particles, result["ok"])

    def total(self, merged=None):
        out = SnapshotTiming()
        for groups in self.haloes.values():
            for flag, row in groups.items():
                if merged is None or flag == merged:
                    out.seconds += row.seconds
                    out.particles += row.particles
                    out.snapshots += row.snapshots
                    out.lost_snapshots += row.lost_snapshots
        # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        if merged is None:
            for row in self.failed.values():
                out.seconds += row.seconds
                out.particles += row.particles
                out.snapshots += row.snapshots
                out.lost_snapshots += row.lost_snapshots
        # AI-GENERATED-END
        return out

    # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    def record_failure(self, sub, snap, seconds, particles, error,
                       directory, suffix):
        self.failed[int(sub)].add(seconds, particles, False)
        detail = dict(variant=self.name, halo=int(sub), snapshot=int(snap),
                      seconds=seconds, particles=particles, traceback=error)
        self.failures.append(detail)
        directory = Path(directory)
        directory.mkdir(parents=True, exist_ok=True)
        path = directory / ("errors_%s.jsonl" % suffix)
        mode = "w" if len(self.failures) == 1 else "a"
        with path.open(mode) as fp:
            fp.write(json.dumps(detail) + "\n")
    # AI-GENERATED-END

    def write(self, directory, suffix, io, run_seconds, shared_variants):
        all_rows, non_merged = self.total(), self.total(False)
        merged = self.total(True)
        failed_seconds = sum(row.seconds for row in self.failed.values())
        failed_particles = sum(row.particles for row in self.failed.values())
        lines = [
            "Tracking benchmark v1",
            "Variant: " + self.name,
            "Workload: " + self.workload,
            "Status: " + ("INCOMPLETE (%d failed snapshot calls)" % len(self.failures)
                           if self.failures else "complete"),
            "",
            "All subhaloes snapshot compute seconds: %.9f" % all_rows.seconds,
            "Non-merged snapshot compute seconds: %.9f" % non_merged.seconds,
            "Merged snapshot compute seconds: %.9f" % merged.seconds,
            "Unclassified failed snapshot compute seconds: %.9f" % failed_seconds,
            "All snapshot throughput [particle-snapshots/s]: %.9f" %
                throughput(all_rows.particles, all_rows.seconds),
            "Non-merged snapshot throughput [particle-snapshots/s]: %.9f" %
                throughput(non_merged.particles, non_merged.seconds),
            "Merged snapshot throughput [particle-snapshots/s]: %.9f" %
                throughput(merged.particles, merged.seconds),
            "Input I/O throughput [particles/s]: %.9f" %
                throughput(io.particles, io.read_seconds),
            "",
            "All particle-snapshots: %d" % all_rows.particles,
            "Non-merged particle-snapshots: %d" % non_merged.particles,
            "Merged particle-snapshots: %d" % merged.particles,
            "Unclassified failed particle-snapshots: %d" % failed_particles,
            "Input particles read: %d" % io.particles,
            "Particle read calls: %d" % io.read_calls,
            "Particle read seconds: %.9f" % io.read_seconds,
            "Input setup seconds: %.9f" % io.setup_seconds,
            "Candidate initialization seconds: %.9f" % sum(self.initialization.values()),
            "Plotting seconds: %.9f" % self.plot_seconds,
            "History output seconds: %.9f" % self.output_seconds,
            "Shared run wall seconds before benchmark output: %.9f" % run_seconds,
            "Variants sharing input reads: " + ",".join(shared_variants),
        ]
        for flag, title in [(False, "Non-merged snapshots by halo"),
                            (True, "Merged snapshots by halo")]:
            lines += ["", title,
                      "halo seconds particle_snapshots particle_snapshots_per_second snapshots not_ok_snapshots"]
            rows = [(sub, groups[flag]) for sub, groups in self.haloes.items()
                    if groups[flag].snapshots]
            for sub, row in sorted(rows):
                lines.append("%d %.9f %d %.9f %d %d" % (
                    sub, row.seconds, row.particles,
                    throughput(row.particles, row.seconds),
                    row.snapshots, row.lost_snapshots))
            if not rows:
                lines.append("(none)")
        # AI-GENERATED-BEGIN: v=1; task="run expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        if self.failures:
            lines += ["", "Unclassified failed snapshots by halo",
                      "halo seconds particle_snapshots snapshots"]
            for sub, row in sorted(self.failed.items()):
                if row.snapshots:
                    lines.append("%d %.9f %d %d" % (
                        sub, row.seconds, row.particles, row.snapshots))
            lines += ["", "Failure details: errors_%s.jsonl" % suffix,
                      "All totals include failed attempts; merged/non-merged groups exclude them.",
                      "Failed attempts have no returned merger flag and are not fabricated detections."]
        # AI-GENERATED-END
        lines += [
            "", "Initialization by halo", "halo seconds",
            *["%d %.9f" % (sub, seconds)
              for sub, seconds in sorted(self.initialization.items())],
            "", "Definitions",
            "Groups use each snapshot's returned IsMerged flag, not a halo's final flag.",
            "A halo can appear in both groups. Non-merged includes non-detections without a merged flag.",
            "Snapshot compute includes candidate calls, Python/C copies and result conversion.",
            "It excludes initialization, input loading, plotting and history/report output.",
            "Particle-snapshots count all valid input particles supplied to each timed call.",
            "I/O counts particle records returned for ALL haloes by shared smooth/current reads.",
            "I/O includes the initial smooth read for core IDs; it is measured once, not per variant.",
            "I/O throughput excludes metadata/reader/core-index setup, recorded separately.",
            "Input records may repeat across halo arrays; no unique-ID deduplication is applied.",
            "Run wall time includes all variants and output; it is not a per-variant compute time.",
            "Warm/cold OS cache state is uncontrolled. This report describes one run.",
        ]
        directory = Path(directory)
        directory.mkdir(parents=True, exist_ok=True)
        path = directory / ("benchmark_%s.txt" % suffix)
        path.write_text("\n".join(lines) + "\n")
        return path
# AI-GENERATED-END
