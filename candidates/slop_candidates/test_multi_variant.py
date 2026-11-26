# AI-GENERATED-BEGIN: v=1; task="test shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Verify that multiple candidates share particle reads and retain histories."""
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, call, patch

import numpy as np

import driver
from test_plot import catalogues


class TestMultiVariant(unittest.TestCase):
    def test_particle_reads(self):
        rs, sf, hist = catalogues()
        p = []
        for sub in range(4):
            part = np.zeros(1, dtype=[("x", "f4", 3), ("v", "f4", 3),
                                     ("id", "i8"), ("smooth", "?")])
            part["id"], part["smooth"] = sub, True
            p.append(part)
        reader = Mock()
        reader.read.return_value = p
        reader.core_indices.return_value = np.zeros((4, 1), dtype=int)
        result = dict(x=np.array([20., 0, 0]), v=np.zeros(3), m=1e8,
                      r50=1., is_merged=False, ok=True,
                      names=[], particles=[])
        names = ["Variant-C", "Variant-D", "Variant-E", "Variant-F"]
        with tempfile.TemporaryDirectory() as tmp:
            args = SimpleNamespace(candidate=",".join(names), sub=[1, 2],
                                   base_dir=tmp, mock_particles=False,
                                   plots_dir=tmp)
            with patch.multiple(
                driver.symlib,
                get_host_directory=lambda *args: tmp,
                scale_factors=lambda *args: np.array([0.25, 0.5, 1.]),
                read_rockstar=lambda *args: (rs, hist),
                read_symfind=lambda *args: (sf, hist),
                simulation_parameters=lambda *args: {
                    "mp": 1e6, "eps": 0.1, "h100": 1},
                Particles=lambda *args: reader,
            ), patch.object(driver.wrapper, "InitCandidate") as init, \
                    patch.object(driver.wrapper, "RunCandidate",
                                 return_value=result) as run, \
                    patch.object(driver.wrapper, "DeleteCandidate") as delete, \
                    patch.object(driver.plot, "init_subhalo_plots",
                                 side_effect=lambda *args: [Mock()]):
                driver.run_host(args, "MWest", 0)
            # Initialization reads smooth IDs once; each active snapshot's
            # current particles are read once for all variants and subhaloes.
            self.assertEqual(reader.read.call_args_list, [
                call(2, mode="smooth"), call(1, mode="current"),
                call(2, mode="current")])
            # Every variant/branch gets its own persistent registry entry.
            self.assertEqual(init.call_count, 8)
            self.assertEqual(delete.call_count, 8)
            self.assertEqual(run.call_count, 16)
            # Independent scalar histories survive after particle sets clear.
            for name in names:
                # AI-GENERATED-BEGIN: v=1; task="test tracking benchmarks and spherical variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
                report = Path(tmp) / name / "MWest" / "h00"
                text = (report / ("benchmark_%s_MWest_h00.txt" % name)).read_text()
                # Each variant receives its own counts and the same shared I/O.
                self.assertIn("All particle-snapshots: 4", text)
                self.assertIn("Non-merged particle-snapshots: 4", text)
                self.assertIn("Merged particle-snapshots: 0", text)
                self.assertIn("Input particles read: 12", text)
                self.assertIn("Particle read calls: 3", text)
                # AI-GENERATED-END
                for sub in [1, 2]:
                    directory = Path(tmp) / name / "MWest" / "h00"
                    files = list((directory / f"s{sub:04d}").glob("history*.npz"))
                    self.assertEqual(len(files), 1, (name, sub))
                    with np.load(files[0]) as saved:
                        np.testing.assert_array_equal(saved["ok"],
                                                      [False, True, True])
                        self.assertNotIn("particles", saved.files)

    def test_candidate_names(self):
        for value, want in [
            ("Variant-C", ["Variant-C"]),
            ("Variant-C, Variant-F", ["Variant-C", "Variant-F"]),
        ]:
            # Whitespace and a single name remain valid CLI inputs.
            self.assertEqual(driver.candidate_names(value), want)
        for value in ["", "Variant-C,", "Variant-C,Variant-C"]:
            # Empty or repeated candidates must not initialize duplicate IDs.
            with self.assertRaises(ValueError):
                driver.candidate_names(value)


if __name__ == "__main__":
    unittest.main()
# AI-GENERATED-END
