# AI-GENERATED-BEGIN: v=1; task="test tracking benchmarks and spherical variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, patch

import numpy as np

from benchmark import Benchmark, InputTiming
import benchmark_symfind1
import driver
import wrapper
from test_plot import catalogues


class TestBenchmark(unittest.TestCase):
    # AI-GENERATED-BEGIN: v=1; task="test expanded tracking comparison"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    def test_target_cut(self):
        npeak = np.array([100000., 300., 300.0001, 299.9])
        got = driver.select_targets(npeak, -1, 300.)
        # The host and exact boundary must be excluded by the strict cut.
        np.testing.assert_array_equal(got, [2])
        # Explicit targets continue to override the mass-threshold selection.
        self.assertEqual(driver.select_targets(npeak, [1], 300.), [1])

    def test_continue_error(self):
        rs, sf, hist = catalogues()
        result = dict(x=np.zeros(3), v=np.zeros(3), m=1., r50=0.,
                      is_merged=False, ok=True, names=[], particles=[])

        def find(name, sub, parts, snap, data):
            if sub == 1 and snap == 1:
                raise ValueError("planned test failure")
            return driver.to_result_dtype(snap, result)

        backend = SimpleNamespace(
            init_candidate=Mock(), run_candidate=find, delete_candidate=Mock(),
            workload_description=lambda name: "test failure handling",
            plots_enabled=lambda name: False, history_enabled=lambda name: False,
            continue_on_error=lambda name: True)
        with tempfile.TemporaryDirectory() as tmp:
            args = SimpleNamespace(candidate="reference", sub=[1, 2],
                                   base_dir=tmp, plots_dir=tmp,
                                   mock_particles=True, no_plots=False)
            with patch.multiple(
                driver.symlib,
                get_host_directory=lambda *args: tmp,
                scale_factors=lambda *args: np.array([0.25, 0.5, 1.]),
                read_rockstar=lambda *args: (rs, hist),
                read_symfind=lambda *args: (sf, hist),
                simulation_parameters=lambda *args: {
                    "mp": 1e6, "eps": 0.1, "h100": 1},
            ):
                driver.run_host(args, "MWest", 0, backend=backend)
            root = Path(tmp) / "reference" / "MWest" / "h00"
            report = (root / "benchmark_reference_MWest_h00.txt").read_text()
            errors = (root / "errors_reference_MWest_h00.jsonl").read_text()
            # The failed attempt contributes to all work, not a guessed flag.
            self.assertIn("Status: INCOMPLETE (1 failed snapshot calls)", report)
            self.assertIn("All particle-snapshots: 4000", report)
            self.assertIn("Non-merged particle-snapshots: 3000", report)
            self.assertIn("Unclassified failed particle-snapshots: 1000", report)
            self.assertIn("planned test failure", errors)
            # Reference-only benchmarking must not create halo output folders.
            self.assertEqual(list(root.glob("s*")), [])
            self.assertEqual(backend.delete_candidate.call_count, 2)

    def test_variant_plot_options(self):
        args = SimpleNamespace(candidate="Variant-CS," + benchmark_symfind1.NAME,
                               suite="MWest", host=0)
        with tempfile.TemporaryDirectory() as tmp:
            source = Path(tmp) / "subfind.py"
            source.write_text("# test module\n")
            with patch.object(driver, "parse_args", return_value=args), \
                    patch.object(driver, "run_host") as run, \
                    patch.object(driver, "valid_candidate", return_value=True), \
                    patch.object(driver.symlib, "n_hosts", return_value=1), \
                    patch.object(driver.palette, "configure") as palette, \
                    patch.object(benchmark_symfind1, "load_subfind", return_value=Mock()):
                benchmark_symfind1.main([
                    "--variant-plots", "--continue-reference-errors",
                    "--subfind-path", str(source)])
        backend = run.call_args.kwargs["backend"]
        # The combined entry point enables styled variant plots while leaving
        # the approximation benchmark-only and limiting tolerated failures.
        self.assertFalse(args.no_plots)
        palette.assert_called_once_with(True)
        self.assertTrue(backend.plots_enabled("Variant-CS"))
        self.assertTrue(backend.history_enabled("Variant-CS"))
        self.assertFalse(backend.plots_enabled(benchmark_symfind1.NAME))
        self.assertFalse(backend.history_enabled(benchmark_symfind1.NAME))
        self.assertTrue(backend.continue_on_error(benchmark_symfind1.NAME))
        self.assertFalse(backend.continue_on_error("Variant-CS"))
    # AI-GENERATED-END

    def test_reference_cli(self):
        args = SimpleNamespace(candidate=benchmark_symfind1.NAME,
                               suite="MWest", host=0)
        with tempfile.TemporaryDirectory() as tmp:
            source = Path(tmp) / "subfind.py"
            source.write_text("# test module\n")
            with patch.object(driver, "parse_args", return_value=args) as parse, \
                    patch.object(driver, "run_host") as run, \
                    patch.object(driver.symlib, "n_hosts", return_value=1), \
                    patch.object(benchmark_symfind1, "load_subfind", return_value=Mock()):
                benchmark_symfind1.main([
                    "--sub", "12,26", "--subfind-path", str(source)])
        # --sub must reach the ordinary parser, not abbreviate --subfind-path.
        self.assertEqual(parse.call_args.args[0], [
            "--candidate", benchmark_symfind1.NAME, "--sub", "12,26"])
        self.assertFalse(parse.call_args.kwargs["validate_candidates"])
        self.assertTrue(args.no_plots)
        self.assertEqual(run.call_count, 1)

    def test_snapshot_groups(self):
        bench = Benchmark("test", [12, 26])
        for sub, seconds, particles, merged, ok in [
            (12, 2., 20, False, True),
            (12, 3., 9, True, False),
            (26, 1., 5, False, False),
        ]:
            bench.record(sub, seconds, particles,
                         dict(is_merged=merged, ok=ok))
        # The same halo contributes to both groups, not a final/ever cohort.
        self.assertEqual(bench.total().seconds, 6.)
        self.assertEqual(bench.total(False).seconds, 3.)
        self.assertEqual(bench.total(True).seconds, 3.)
        self.assertEqual(bench.total().particles, 34)
        self.assertEqual(bench.total(False).particles, 25)
        self.assertEqual(bench.total(True).particles, 9)
        self.assertEqual(bench.total(False).lost_snapshots, 1)
        io = InputTiming()
        reader = Mock()
        reader.read.return_value = [np.empty(4), np.empty(6)]
        with patch("benchmark.perf_counter", side_effect=[10., 12.]):
            io.read(reader, 3, "current")
        # Shared I/O counts all records returned by the one measured read.
        self.assertEqual(io.particles, 10)
        self.assertEqual(io.read_seconds, 2.)
        self.assertEqual(io.read_calls, 1)
        with tempfile.TemporaryDirectory() as tmp:
            path = bench.write(tmp, "test", io, 20., ["test"])
            text = path.read_text()
        # Both categories and particle-based throughput must be written first.
        self.assertIn("Input I/O throughput [particles/s]: 5.000000000", text)
        self.assertIn("Non-merged snapshot throughput [particle-snapshots/s]: 8.333333333", text)
        self.assertIn("Merged snapshot throughput [particle-snapshots/s]: 3.000000000", text)
        self.assertLess(text.index("All subhaloes snapshot compute"),
                        text.index("Non-merged snapshots by halo"))
        self.assertIn("12 2.000000000 20", text)
        self.assertIn("12 3.000000000 9", text)

    def test_empty_report(self):
        bench = Benchmark("empty", [])
        with tempfile.TemporaryDirectory() as tmp:
            text = bench.write(tmp, "empty", InputTiming(), 0., ["empty"]).read_text()
        # Empty runs/groups must have finite zero throughput and explicit rows.
        self.assertIn("[particles/s]: 0.000000000", text)
        self.assertEqual(text.count("(none)"), 2)

    def test_reference_backend(self):
        subfind = Mock()
        subfind.subfind.return_value = (
            np.array([[20., 0, 0], [30., 0, 0]]), np.zeros((2, 3)),
            np.array([2., 1.]), np.array([1, 0, 0]), np.array([1, 2]))
        backend = benchmark_symfind1.SymfindApprox(subfind, "test module")
        data = SimpleNamespace(param={"mp": 1e8, "eps": 1., "h100": 1.},
                               a=np.array([0.5]),
                               rs=np.zeros((1, 1), dtype=[("x", "f8", 3)]))
        part = np.zeros(4, dtype=[("x", "f4", 3), ("v", "f4", 3),
                                  ("id", "i8"), ("smooth", "?")])
        part["id"] = [10, 20, 30, 40]
        part["smooth"] = [True, True, True, False]
        result = dict(x=np.array([30., 0, 0]), v=np.zeros(3), m=4e8,
                      r50=1., is_merged=False, ok=True, names=[], particles=[])
        with patch.object(wrapper, "InitCandidate"), \
                patch.object(wrapper, "RunCandidate", return_value=result) as run, \
                patch.object(wrapper, "DeleteCandidate"):
            backend.init_candidate(benchmark_symfind1.NAME, 12, 0,
                                   np.array([10]), data)
            got = backend.run_candidate(benchmark_symfind1.NAME, 12, part, 0, data)
            backend.delete_candidate(benchmark_symfind1.NAME, 12)
        # Actual voter ID 10 selects peak 1; all four inputs enter unbinding.
        np.testing.assert_array_equal(run.call_args.args[2]["CenterX"], [30., 0, 0])
        self.assertEqual(len(run.call_args.args[3]["id"]), 4)
        self.assertEqual(subfind.subfind.call_args.args[0].shape, (3, 3))
        self.assertEqual(subfind.subfind.call_args.kwargs["k"], 16)
        self.assertTrue(got["ok"])


if __name__ == "__main__":
    unittest.main()
# AI-GENERATED-END
