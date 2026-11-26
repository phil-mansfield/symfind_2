# AI-GENERATED-BEGIN: v=1; task="test energy distribution plots"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Verify panel data and the infall radius convention without invoking TeX."""

from pathlib import Path
from math import erf
import tempfile
import unittest
from unittest.mock import patch

import h5py
import numpy as np

import plot


class TestEnergyPlot(unittest.TestCase):
    def test_counts(self):
        cases = [
            (0, r"${\rm Np} = 0$"),
            (999, r"${\rm Np} = 999$"),
            (1000, r"${\rm Np} = 1.00\times10^{3}$"),
            (1234, r"${\rm Np} = 1.23\times10^{3}$"),
            (9999, r"${\rm Np} = 1.00\times10^{4}$"),
        ]
        for count, want in cases:
            with self.subTest(count=count):
                self.assertEqual(plot.particle_label(count), want)

    def test_cdf(self):
        cases = [
            ([3, 1, 1], [0, 1, 1, 3], [0, 1/3, 2/3, 1]),
            ([0], [0, 0], [0, 1]),
            ([], [], []),
        ]
        for values, want_x, want_y in cases:
            with self.subTest(values=values):
                got_x, got_y = plot.empirical_cdf(values)
                np.testing.assert_array_equal(got_x, want_x)
                np.testing.assert_allclose(got_y, want_y)

    def test_gaussian(self):
        x = np.array([2-np.sqrt(2), 2, 2+np.sqrt(2)])
        got = plot.gaussian_cdf(x, [1, 3])
        want = [0.15865525393145707, 0.5, 0.8413447460685429]
        np.testing.assert_allclose(got, want, rtol=1e-14)
        for values in [[], [1], [2, 2]]:
            with self.subTest(values=values):
                self.assertIsNone(plot.gaussian_cdf(x, values))

    def test_panels(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "particles.hdf5"
            with h5py.File(path, "w") as data:
                infall = data.create_group("infall")
                infall["r"] = [0, 2, 20, np.nan]
                infall["ok"] = [1, 1, 1, 0]

                for role, scale in [("infall", 1), ("intermediate", 2),
                                    ("final", 3)]:
                    group = data.require_group(role)
                    if role != "infall":
                        group["r"] = [0, 2*scale, 20*scale, np.nan]
                        group["ok"] = [1, 1, 1, 0]
                    group["v2"] = [0, 8, 18, np.nan]
                    group.attrs["snapshot"] = [17]
                    for j, (method, _, _) in enumerate(plot.METHODS):
                        phi = scale*np.array([-9-j, -j, -2*j, -100000.0])
                        if method == "tree_iter":
                            phi[2] = np.inf
                        group[f"phi_{method}"] = phi
                        group[f"bound_{method}"] = np.arange(4) < j
                    if role == "infall":
                        phi_min = plot.infall_phi_min(group)
                        self.assertEqual(phi_min, -12)

                    def check_figure(fig, *args, **kwargs):
                        self.assertEqual(len(fig.axes), 4)
                        np.testing.assert_array_equal(fig.get_size_inches(),
                                                      [14, 14])
                        for j, ax in enumerate(fig.axes):
                            self.assertEqual(ax.get_xscale(), "log")
                            self.assertEqual(ax.get_yscale(), "linear")
                            np.testing.assert_allclose(ax.get_xlim(), [0.01, 10])
                            np.testing.assert_allclose(ax.get_ylim(), [-1.1, 0.5])
                            got = ax.collections[0].get_offsets()
                            want = [[scale, (4-j*scale)/12],
                                    [10*scale, (9-2*j*scale)/12]]
                            if j == 1:
                                want = want[:1]
                            np.testing.assert_allclose(got, want)
                            np.testing.assert_allclose(
                                ax.lines[0].get_xdata(), [1.5, 1.5])
                            self.assertEqual(ax.texts[0].get_text(),
                                             plot.particle_label(j))
                            self.assertEqual(ax.get_legend() is not None, j == 0)

                    # Inspect finite-energy selection, including +Inf from
                    # unbinding, and reuse the common infall energy scale.
                    with patch.object(plot.plt.Figure, "savefig",
                                      new=check_figure):
                        plot.plot_snapshot(group, 12, role, 2, 3,
                                           phi_min, Path(directory)/"test.png")

    def test_cdf_panels(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "particles.hdf5"
            with h5py.File(path, "w") as data:
                group = data.create_group("snapshot")
                group["r"] = 2*np.array([
                    0, 0.25, 0.5, 0.75, 1, 1.5, 2, 2.5, 3, 4, 0.1])
                group["v2"] = np.arange(11)**2 * 4
                group["ok"] = [1]*10 + [0]
                group.attrs["snapshot"] = [17]
                for j, (method, _, _) in enumerate(plot.METHODS):
                    bound = np.ones(11, dtype=bool)
                    if j == 0:
                        bound[7] = False
                    elif j == 1:
                        bound[1] = False
                    elif j == 2:
                        bound[3] = False
                    elif j == 3:
                        bound[:] = False
                    group[f"bound_{method}"] = bound

                saved = []

                def check_figure(fig, output, **kwargs):
                    saved.append(output)
                    is_squared = output.name.startswith("cdf_v2_")
                    self.assertEqual(len(fig.axes), 4)
                    np.testing.assert_array_equal(fig.get_size_inches(),
                                                  [14, 14])
                    for j, ax in enumerate(fig.axes):
                        self.assertEqual(ax.get_xscale(), "linear")
                        self.assertEqual(ax.get_yscale(), "linear")
                        np.testing.assert_allclose(ax.get_ylim(), [0, 1])
                        self.assertEqual(ax.get_xlim()[0], 0)
                        maximum = 196 if is_squared else 14
                        self.assertGreaterEqual(ax.get_xlim()[1], maximum)
                        empirical = [line for line in ax.lines
                                     if line.get_linestyle() == "-"]
                        gaussians = [line for line in ax.lines
                                     if line.get_linestyle() == "--"]
                        self.assertEqual(len(empirical), 4)
                        self.assertEqual(len(gaussians), 1 if j in [0, 2] else 0)
                        for k, line in enumerate(empirical):
                            self.assertEqual(line.get_linewidth(), 3)
                            self.assertNotIn("(N=", line.get_label())
                            self.assertNotIn(r"\chi", line.get_label())
                            self.assertNotIn("A^2/N", line.get_label())
                            empty = (j == 3 or (j == 2 and k == 1) or
                                     (j == 0 and k == 3))
                            if empty:
                                want_x, want_y = [], []
                            elif k == 0:
                                want_x, want_y = [0, 0, 2], [0, 0.5, 1]
                                if j == 1:
                                    want_x, want_y = [0, 0], [0, 1]
                            else:
                                # Exact r50 boundaries are excluded.
                                want_x, want_y = [0, 4*k+2], [0, 1]
                            if is_squared:
                                want_x = np.array(want_x)**2
                            np.testing.assert_allclose(line.get_xdata(),
                                                       want_x)
                            np.testing.assert_allclose(line.get_ydata(),
                                                       want_y)
                        for line in gaussians:
                            self.assertEqual(line.get_linewidth(), 1.5)
                            self.assertEqual(line.get_color(),
                                             empirical[0].get_color())
                            x = line.get_xdata()
                            # This bin contains speeds 0 and 2, or squared
                            # speeds 0 and 4, with sample variance ddof=1.
                            mean = 2 if is_squared else 1
                            sigma = np.sqrt(2)*mean
                            want = [0.5*(1+erf((xx-mean)/(np.sqrt(2)*sigma)))
                                    for xx in x]
                            np.testing.assert_allclose(line.get_ydata(), want,
                                                       atol=1e-15)

                # Verify both quantities, method-specific bound masks,
                # current-r50 bins, zero speed, and empty CDFs.
                with patch.object(plot.plt.Figure, "savefig",
                                  new=check_figure):
                    plot.plot_cdfs(group, 12, "final", 2, Path(directory))
                self.assertEqual([p.name for p in saved], [
                    "cdf_v_final_snap_017.png",
                    "cdf_v2_final_snap_017.png",
                ])

    def test_labels(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "particles.hdf5"
            with h5py.File(path, "w") as group:
                group["r"] = np.full(20, 0.25)
                group["v2"] = [1]*10 + [9]*10
                group["ok"] = np.ones(20, dtype=np.uint8)
                group.attrs["snapshot"] = [17]
                for method, _, _ in plot.METHODS:
                    group[f"bound_{method}"] = np.ones(20, dtype=np.uint8)

                def check_figure(fig, *args, **kwargs):
                    for ax in fig.axes:
                        labels = [text.get_text() for text in
                                  ax.get_legend().get_texts()]
                        want = [label for _, _, label, _ in plot.RADIAL_BINS]
                        self.assertEqual(labels, want)

                # Populated and empty bins both have plain radial labels.
                with patch.object(plot.plt.Figure, "savefig",
                                  new=check_figure):
                    plot.plot_cdfs(group, 12, "final", 1, Path(directory))


if __name__ == "__main__":
    unittest.main()
# AI-GENERATED-END
