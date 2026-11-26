# AI-GENERATED-BEGIN: v=1; task="test VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Integration tests; build the shared library with make before running."""
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import numpy as np

import driver
import wrapper


class TestCandidateBridge(unittest.TestCase):
    def setUp(self):
        self.part = {
            "x": np.array([[0, 0, 0], [1, 0, 0], [3, 0, 0], [2, 0, 0]],
                          dtype=np.float32),
            "v": np.array([[0, 0, 0], [4, 0, 0], [1000, 0, 0], [3.2, 0, 0]],
                          dtype=np.float32),
            "id": np.array([10, 20, 30, 40], dtype=np.int64),
            "smooth": np.array([True, True, True, False]),
        }
        self.cores = np.array([10, 20], dtype=np.int64)

    def test_candidates(self):
        cases = [
            ("CoreMean", {}, {}, [10, 20], [True, True]),
            ("Variant-B", {"RockstarX": [1., 0., 0.],
                           "RockstarV": [3.2, 0., 0.], "RockstarOk": [True],
                           "mp": 1e8, "eps": 1.},
             {"snap": 0, "a": 1.}, [10, 20, 40], [True, True, False]),
            ("Variant-A", {"mp": 1e8, "eps": 1., "k": 2},
             {"a": 1., "HostX": [1000., 0., 0.]},
             [10, 20, 40], [True, True, False]),
            # AI-GENERATED-BEGIN: v=1; task="test tracking benchmarks and spherical variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
            ("Variant-CS", {"mp": 1e8, "eps": 1., "k": 2},
             {"a": 1., "HostX": [1000., 0., 0.]},
             [10, 20, 40], [True, True, False]),
            ("Variant-FS", {"mp": 1e8, "eps": 1., "k": 2},
             {"a": 1., "HostX": [1000., 0., 0.]},
             [10, 20, 40], [True, True, False]),
            # AI-GENERATED-END
            ("TestCandidate", {"Increment": 1.}, {}, [], []),
        ]
        for name, init, cfg, want_ids, want_smooth in cases:
            with self.subTest(candidate=name):
                # Exercise a strided input mask as returned by structured arrays.
                self.part["smooth"] = np.array(
                    [True, False, True, False, True, False, False, False])[::2]
                wrapper.InitCandidate(name, 100, init, self.cores)
                try:
                    got = wrapper.RunCandidate(name, 100, cfg, self.part)
                finally:
                    wrapper.DeleteCandidate(name, 100)
                # All current candidates must accept the expanded bridge input.
                self.assertTrue(got["ok"], name)
                if not want_ids:
                    # TestCandidate intentionally returns no diagnostic particles.
                    self.assertEqual(got["particles"], [], name)
                    continue
                # Output masks must survive C allocation, copying, and release.
                np.testing.assert_array_equal(
                    got["particles"][0]["id"], want_ids, err_msg=name)
                np.testing.assert_array_equal(
                    got["particles"][0]["smooth"], want_smooth, err_msg=name)
                # Masks returned to Python must be boolean arrays.
                self.assertEqual(got["particles"][0]["smooth"].dtype,
                                 np.dtype(bool), name)
                if name == "Variant-A":
                    # The complete bridge must preserve the weighted peak velocity.
                    np.testing.assert_allclose(got["v"], [3.2, 0, 0], atol=1e-12)
                    # The non-smooth bound particle contributes to remnant mass.
                    self.assertEqual(got["m"], 3e8, name)

    def test_invalid_masks(self):
        for smooth in [np.array([True]), np.ones(4, dtype=np.int32),
                       np.ones((4, 1), dtype=bool)]:
            with self.subTest(mask=smooth):
                part = dict(self.part, smooth=smooth)
                # Invalid mask shape, dtype, or length must fail before crossing C.
                with self.assertRaisesRegex(ValueError, "smooth"):
                    wrapper.RunCandidate("CoreMean", 0, {}, part)

    def test_driver(self):
        p = np.zeros(4, dtype=[("x", "f4", 3), ("v", "f4", 3),
                              ("id", "i8"), ("smooth", "?")])
        for field in self.part:
            p[field] = self.part[field]
        data = SimpleNamespace(a=np.array([0.5]),
                               rs=np.zeros((1, 1), dtype=[("x", "f8", 3)]),
                               param={"mp": 2e8, "eps": 2., "h100": 2.})
        with patch.object(driver.wrapper, "InitCandidate") as init:
            driver.init_candidate("Variant-A", 1, 0, self.cores, data)
        # Driver initialization converts masses and comoving softening out of h.
        self.assertEqual(init.call_args.args[2], {"mp": 1e8, "eps": 1.})
        with patch.object(driver.wrapper, "RunCandidate",
                          return_value={}) as run, \
                patch.object(driver, "to_result_dtype", return_value=None):
            driver.run_candidate("Variant-A", 1, p, 0, data)
        # The driver must pass current-particle masks without prefiltering mass.
        np.testing.assert_array_equal(run.call_args.args[3]["smooth"],
                                      self.part["smooth"])
        # Run configuration supplies the actual snapshot scale factor.
        self.assertEqual(run.call_args.args[2]["snap"], 0)
        self.assertEqual(run.call_args.args[2]["a"], 0.5)
        # AI-GENERATED-BEGIN: v=1; task="test VariantA snapshot merger detection"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
        # Host coordinates must use the same frame as the particle centers.
        np.testing.assert_array_equal(
            run.call_args.args[2]["HostX"], [0., 0., 0.])
        # AI-GENERATED-END


if __name__ == "__main__":
    unittest.main()
# AI-GENERATED-END
