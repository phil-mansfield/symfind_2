# AI-GENERATED-BEGIN: v=1; task="test per-host plot driver"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Exercise the all-subhalo driver branch with synthetic catalogue data."""
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np
import palette

import driver
import plot


def catalogues():
    dtype = [("x", "f8", 3), ("m", "f8"), ("rvir", "f8"),
             ("ok", "?"), ("ok_rs", "?"), ("m_raw", "f8"),
             ("r_half", "f8"), ("r_half_rs", "f8")]
    rs = np.zeros((4, 3), dtype=dtype)
    rs["m"][0] = 1e12
    rs["rvir"][0] = 200
    rs["m"][1:] = 1e8
    rs["x"][1:, :, 0] = np.array([20, 80, 120])[:, None]
    rs["ok"] = True
    sf = rs.copy()
    sf["ok_rs"] = True
    sf["m_raw"] = sf["m"]
    sf["r_half"] = sf["r_half_rs"] = 1
    hist = np.zeros(4, dtype=[("mpeak_pre", "f8"),
                              ("first_infall_snap", "i4")])
    hist["mpeak_pre"] = [1e12, 4e10, 4e9, 1e8]
    hist["first_infall_snap"] = 1
    return rs, sf, hist


class TestHostPlots(unittest.TestCase):
    def setUp(self):
        palette.configure(False)

    def tearDown(self):
        plt.close("all")

    def test_samples(self):
        rs, sf, hist = catalogues()
        data = SimpleNamespace(n_sub=4, targets=[1, 2], rs=rs, sf=sf,
                               hist=hist, candidate="Candidate",
                               param={"mp": 1e6, "h100": 1})
        haloes = np.zeros(rs.shape, dtype=driver.HALO_DTYPE)
        haloes["m"], haloes["ok"] = rs["m"], rs["ok"]
        haloes["x"] = rs["x"]
        for name, _, radius, npeak, _, got in plot.host_samples(haloes, data):
            # Host and unprocessed branches must be excluded in every method.
            np.testing.assert_array_equal(
                got, [False, True, True, False], err_msg=name)
            # Radii and resolution must use physical host and particle units.
            np.testing.assert_allclose(radius, [0, 0.1, 0.4, 0.6])
            # Peak particle counts must divide peak mass by physical mp.
            np.testing.assert_allclose(npeak, [1e6, 4e4, 4e3, 100])
        # Constructing plotting masks must not change catalogue validity.
        self.assertTrue(rs["ok"].all() and sf["ok"].all())
        sf["ok_rs"][1, -1] = False
        got = plot.host_samples(haloes, data)[1][-1]
        # Rockstar comparisons use the paper's corrected validity mask.
        np.testing.assert_array_equal(got, [False, False, True, False])

    def test_driver(self):
        for empty in [False, True]:
            with self.subTest(empty_selection=empty), tempfile.TemporaryDirectory() as tmp:
                rs, sf, hist = catalogues()
                if empty:
                    hist["mpeak_pre"][1:] = 1e8
                args = SimpleNamespace(candidate="TestCandidate", sub=-1,
                                       base_dir=tmp, mock_particles=True,
                                       plots_dir=tmp)
                result = dict(x=np.array([20., 0, 0]), v=np.zeros(3),
                              m=1e8, r50=1, is_merged=False, ok=True,
                              names=[], particles=[])
                with patch.multiple(
                    driver.symlib,
                    get_host_directory=lambda *args: tmp,
                    scale_factors=lambda *args: np.array([0.25, 0.5, 1.0]),
                    read_rockstar=lambda *args: (rs, hist),
                    read_symfind=lambda *args: (sf, hist),
                    simulation_parameters=lambda *args: {
                        "mp": 1e6, "h100": 1, "eps": 0.1},
                ), patch.object(driver.wrapper, "InitCandidate"), \
                        patch.object(driver.wrapper, "RunCandidate", return_value=result), \
                        patch.object(driver.wrapper, "DeleteCandidate"):
                    driver.run_host(args, "MWest", 0)
                out = Path(tmp) / "TestCandidate" / "MWest" / "h00"
                for prefix in ["mass_function", "radial_cdf"]:
                    got = out / (prefix + "_TestCandidate_MWest_h00.png")
                    # Both host plots must render, even with no selected haloes.
                    self.assertTrue(got.is_file(), str(got))
                    # The saved file must contain rendered image data.
                    self.assertGreater(got.stat().st_size, 1000, str(got))
                want = [] if empty else ["s0001", "s0002"]
                got = sorted(p.name for p in out.iterdir() if p.is_dir())
                # Per-subhalo output must be limited to selected branches.
                self.assertEqual(got, want)
                for sub in want:
                    got = list((out / sub / "projections").glob("*.png"))
                    # The tagging snapshot must be rendered in the driver.
                    self.assertEqual(len(got), 1, sub)
                    got = list((out / sub).glob("mass_loss_*.png"))
                    # The paper-style two-panel history must be rendered.
                    self.assertEqual(len(got), 1, sub)
                # Rendering must release all figures during multi-host runs.
                self.assertEqual(plt.get_fignums(), [])

# AI-GENERATED-END

# AI-GENERATED-BEGIN: v=1; task="test projection cadence and fallback"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"

class TestProjections(unittest.TestCase):
    def test_density(self):
        x = np.array([[0, 0, 0], [3, 0, 0], [0, 4, 0], [3, 4, 0]])
        got = plot.projected_density(x, 2, np.zeros(3), 2, 4, 0, grid_size=9)
        # At the origin: distances 0,3,4,5, h=2.5; reference spline sum=1.144.
        want = 2 * 1.144 / (np.pi * 2.5**2)
        self.assertAlmostEqual(got[4, 4], want)
        for x in [np.empty((0, 3)), np.zeros((1, 3)), np.zeros((10, 3))]:
            got = plot.projected_density(x, 2, np.zeros(3), 2, 128, 0,
                                         grid_size=9)
            # Sparse and coincident particle sets must remain renderable.
            self.assertTrue(np.isfinite(got).all())

    def test_cadence(self):
        palette.configure(False)
        rs, sf, hist = catalogues()
        rs, sf = np.repeat(rs[:, :1], 13, axis=1), np.repeat(sf[:, :1], 13, axis=1)
        with tempfile.TemporaryDirectory() as tmp:
            data = SimpleNamespace(rs=rs, sf=sf, hist=hist, a=np.ones(13),
                                   param={"mp": 1e6, "h100": 1, "eps": 0.1},
                                   output_dir=Path(tmp), suffix="test",
                                   candidate="Candidate")
            result = dict(x=np.array([20., 0, 0]), r50=1, ok=True,
                          names=[], particles=[])
            p = [None, {"x": np.zeros((10, 3))}]
            plotter = plot.ParticleProjection(data, 1)
            with patch.object(plot, "projected_density",
                              return_value=np.ones((9, 9))):
                for snap in range(13):
                    result["ok"] = snap != 11
                    plotter.update(snap, p, result)
            got = sorted(path.name for path in
                         (Path(tmp) / "s0001" / "projections").glob("*.png"))
            want = ["projection_test_s0001_snap001.png",
                    "projection_test_s0001_snap011.png"]
            # Cadence is relative to infall, not the snapshot number modulo 10.
            self.assertEqual(got, want)
            center, radius = plot.projection_view(data, 1, 11, dict(ok=False))
            # Absent candidates must use the host center and full virial radius.
            np.testing.assert_array_equal(center, np.zeros(3))
            self.assertEqual(radius, 200)
            # Streaming frames must not leave Matplotlib figures open.
            self.assertEqual(plt.get_fignums(), [])


if __name__ == "__main__":
    unittest.main()
# AI-GENERATED-END
