import palette
import matplotlib.pyplot as plt
from palette import pc
import numpy as np

def init_subhalo_plots(data, i_sub):
    # AI-GENERATED-BEGIN: v=1; task="stream candidate particle projections"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    return [MassLoss(data, i_sub), ParticleProjection(data, i_sub)]
    # AI-GENERATED-END

def init_host_plots(data):
    # AI-GENERATED-BEGIN: v=1; task="disable survival plot entry points"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    # Survival plots are disabled. Retain the reference entry points here;
    # ../../symphony_pipeline/scripts/survival.py owns their implementation.
    # These functions still require adaptation to the per-host candidate data.
    # survival.survival_time()
    # survival.convergence_n()
    # AI-GENERATED-END
    return [MassFunction(data),
            RadialCDF(data)]

class BasePlotter:
    def __init__(self, data, i_sub=None):
        self.i_sub = i_sub
        self.data = data

    def update(self, snap, p, haloes):
        pass

    def finish(self, haloes, data, output_dir, suffix):
        pass

# AI-GENERATED-BEGIN: v=1; task="match reference mass-loss panels"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"

class MassLoss(BasePlotter):
    """Paired radius/mass histories following core_tests.plot_mass_loss."""

    def finish(self, haloes, data, output_dir, suffix):
        fig, axes = plt.subplots(2, figsize=(7, 14), sharex=True)
        i = self.i_sub
        rs, sf = data.rs[i], data.sf[i]
        series = [
            (rs, rs["ok"], "m", r"${\rm Rockstar (uncorrected)}$", "o"),
            (rs, rs["ok"] & sf["ok_rs"], "m", r"${\rm Rockstar}$", "r"),
            (sf, sf["ok"], "m_raw", r"${\rm Symfind-1}$", "b"),
            (haloes[i], haloes["ok"][i], "m", r"${\rm %s}$" % data.candidate, "k"),
        ]
        for h, valid, mass_field, label, color in series:
            radius = np.linalg.norm(h["x"], axis=1)
            for ax, values in zip(axes, [radius, h[mass_field]]):
                ok = valid & np.isfinite(values) & (values > 0)
                ax.plot(data.a, np.where(ok, values, np.nan),
                        c=pc(color), label=label)

        for ax, values, label in [
            (axes[0], data.rs["rvir"][0], r"${\rm host}\ R_{\rm vir}$"),
            (axes[1], data.rs["m"][0], r"${\rm host}\ M_{\rm vir}$"),
        ]:
            ok = np.isfinite(values) & (values > 0)
            ax.plot(data.a, np.where(ok, values, np.nan), "--",
                    c=pc("a"), label=label)
            ax.set(yscale="log", xlim=(0, 1))
            ax.legend(loc="lower right", fontsize=14)
        axes[0].set_ylabel(r"$r\ ({\rm kpc})$")
        axes[1].set_ylabel(r"$m\ (M_\odot)$")
        axes[1].set_xlabel(r"$a(t)$")
        fig.subplots_adjust(hspace=0.1)
        fig.savefig(output_dir / ("mass_loss_%s.png" % suffix))
        plt.close(fig)

# AI-GENERATED-END

# AI-GENERATED-BEGIN: v=1; task="stream candidate particle projections"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"

def projected_density(x, mp, center, radius, k, eps, grid_size=201):
    """Project onto x/y with halo_movie_frames.py's spline SPH estimator.

    Query in batches to bound memory. Floor smoothing lengths at physical
    softening or half a pixel so single/coincident particles remain finite.
    Return surface density in Msun/kpc^2; positions and eps are physical kpc.
    """
    from scipy.spatial import cKDTree

    axis = np.linspace(-radius, radius, grid_size)
    xx, yy = np.meshgrid(axis, axis)
    points = np.column_stack((xx.ravel(), yy.ravel()))
    rho = np.zeros(len(points))
    if len(x) == 0:
        return rho.reshape(grid_size, grid_size)

    tree = cKDTree(np.asarray(x)[:, :2] - np.asarray(center)[:2])
    k = min(k, len(x))
    floor = max(eps, radius / (grid_size - 1))
    for start in range(0, len(points), 1024):
        stop = min(start + 1024, len(points))
        distance, _ = tree.query(points[start:stop], k=k)
        distance = distance.reshape(stop - start, k)
        h = np.maximum(distance.max(axis=1) / 2, floor)
        q = distance / h[:, None]
        # Same spline and 2D volume normalization as rho_sph in the reference.
        weight = np.zeros(q.shape)
        inner = q <= 1
        outer = (q > 1) & (q <= 2)
        weight[inner] = 1 - 1.5*q[inner]**2 + 0.75*q[inner]**3
        weight[outer] = 0.25*(2 - q[outer])**3
        rho[start:stop] = mp * weight.sum(axis=1) / (np.pi * h**2)
    return rho.reshape(grid_size, grid_size)


def projection_view(data, i_sub, snap, result):
    """Choose a candidate zoom or the host virial volume when absent."""
    rvir = float(data.rs["rvir"][0, snap])
    eps = data.param["eps"] * data.a[snap] / data.param["h100"]
    if not result["ok"]:
        return np.zeros(3), rvir

    sf = data.sf[i_sub]
    valid = sf["ok"] & np.isfinite(sf["r_half"]) & (sf["r_half"] > 0)
    # The reference keeps the zoom fixed at twice the largest Symfind r_half.
    # Expand it when the current candidate requires a wider field of view.
    radius = max(2 * np.max(sf["r_half"][valid], initial=0),
                 2 * result["r50"], eps, rvir / 200)
    return np.asarray(result["x"]), radius


class ParticleProjection(BasePlotter):
    """Save projections during streaming; retain no particle history."""

    def update(self, snap, p, result):
        data, i = self.data, self.i_sub
        tagging = int(data.hist["first_infall_snap"][i])
        if snap < tagging or (snap - tagging) % 10 != 0:
            return

        output_dir = data.output_dir / f"s{i:04d}" / "projections"
        output_dir.mkdir(parents=True, exist_ok=True)
        mp = data.param["mp"] / data.param["h100"]
        eps = data.param["eps"] * data.a[snap] / data.param["h100"]
        rvir = float(data.rs["rvir"][0, snap])
        center, radius = projection_view(data, i, snap, result)
        tracked = p[i]["x"]
        zoom = tracked
        # VariantB exposes its bound set; other candidates can expose cores
        # or arbitrary diagnostic sets, which are only overplotted below.
        for name, part in zip(result["names"], result["particles"]):
            if name == "Bound" and result["ok"]:
                zoom = part["x"]
                break

        rho = projected_density(tracked, mp, np.zeros(3), rvir, 128, eps)
        if result["ok"]:
            rho_zoom = projected_density(zoom, mp, center, radius, 32, eps)
        else:
            rho_zoom = rho

        fig, axes = plt.subplots(1, 2, figsize=(16, 8))
        for ax, density, origin, halfwidth in zip(
                axes, [rho, rho_zoom], [np.zeros(3), center], [rvir, radius]):
            # Keep the original magma map and surface-density color limits.
            log_rho = np.full(density.shape, 2.5)
            positive = density > 0
            log_rho[positive] = np.log10(density[positive])
            ax.imshow(log_rho, vmin=2.5, vmax=7, origin="lower", cmap="magma",
                      extent=[-halfwidth, halfwidth, -halfwidth, halfwidth])
            self.circles(ax, snap, result, origin, rvir)
            ax.set(xlim=(-halfwidth, halfwidth), ylim=(-halfwidth, halfwidth),
                   xlabel=r"$X\ ({\rm kpc})$", ylabel=r"$Y\ ({\rm kpc})$")

        for name, part, color in zip(result["names"], result["particles"],
                                     ["r", "o", "g", "b", "p"]):
            if name == "Bound":
                continue
            dx = np.asarray(part["x"]) - center
            axes[1].plot(dx[:, 0], dx[:, 1], "o", alpha=0.5,
                         c=pc(color), ms=5, label=name)
        if axes[1].get_legend_handles_labels()[0]:
            axes[1].legend(fontsize=14)
        axes[0].set_title(r"${\rm Tracked particles}$")
        axes[1].set_title(r"${\rm %s}$" % data.candidate if result["ok"] else
                          "Candidate absent: host virial volume")
        fig.suptitle(r"$a(t)=%.3f$; snapshot %d" % (data.a[snap], snap))
        filename = "projection_%s_s%04d_snap%03d.png" % (data.suffix, i, snap)
        fig.savefig(output_dir / filename)
        plt.close(fig)

    def circles(self, ax, snap, result, origin, rvir):
        from matplotlib.patches import Circle

        ax.add_patch(Circle(-origin[:2], rvir, fill=False, color="w", lw=3))
        rs, sf = self.data.rs[self.i_sub, snap], self.data.sf[self.i_sub, snap]
        for valid, position, radius, color, label in [
            (rs["ok"], rs["x"], sf["r_half_rs"], "r", "Rockstar"),
            (sf["ok"], sf["x"], sf["r_half"], "b", "Symfind-1"),
            (result["ok"], result["x"], result["r50"], "k",
             r"${\rm %s}$" % self.data.candidate),
        ]:
            if valid and np.isfinite(radius) and radius > 0:
                ax.add_patch(Circle(np.asarray(position)[:2] - origin[:2],
                                    radius, fill=False, color=pc(color),
                                    lw=1.5, label=label))

# AI-GENERATED-END

class MassAccretionHistory(BasePlotter):
    def finish(self, haloes, data, output_dir, suffix):
        fig, ax = plt.subplots()

        colors = [pc("k"), pc("r"), pc("b")]
        names = [r"${\rm %s}$" % data.candidate,
                 r"${\rm Rockstar}$",
                 r"${\rm Symfind-1}$"]
        hs = [haloes, data.rs, data.sf]
        ls = ["-", "-", "--"]

        for i in range(len(hs)):
            h = hs[i]
            ok, m = h[self.i_sub]["ok"], h[self.i_sub]["m"]

            ax.plot(np.log10(data.a[ok]), np.log10(m[ok]),
                    c=colors[i], label=names[i], ls=ls[i])

            if i == 2:
                ax.plot(np.log10(data.a[ok]),
                        np.log10(data.sf[self.i_sub,ok]["m_raw"]),
                        lw=1.5, ls="--", c=colors[i])

        ax.legend(loc="upper left", fontsize=16)
        ax.set_xlabel(r"$\log_{10}(a(t))$")
        ax.set_ylabel(r"$\log_{10}(m(t))$")
        fig.savefig(output_dir / ("mah_%s.png" % suffix))
        plt.close(fig)

class Trajectory(BasePlotter):
    def finish(self, haloes, data, output_dir, suffix):
        fig, ax = plt.subplots()

        colors = [pc("k"), pc("r"), pc("b")]
        names = [r"${\rm %s}$" % data.candidate,
                 r"${\rm Rockstar}$",
                 r"${\rm Symfind-1}$"]
        hs = [haloes, data.rs, data.sf]

        for i in range(len(hs)):
            h = hs[i]
            ok = h[self.i_sub]["ok"]
            r = np.sqrt(np.sum(h[self.i_sub]["x"]**2, axis=1))

            ax.plot(np.log10(data.a[ok]), np.log10(r[ok]),
                    c=colors[i], label=names[i])


        ax.legend(loc="upper left", fontsize=16)
        ax.set_xlabel(r"$\log_{10}(a(t))$")
        ax.set_ylabel(r"$\log_{10}(r(t))$")
        fig.savefig(output_dir / ("trajectory_%s.png" % suffix))
        plt.close(fig)

# AI-GENERATED-BEGIN: v=1; task="repair per-host comparison plots"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"

# Match the effectively unrestricted mass-loss cuts in core_tests.py.
SHMF_LIM = 1e6
RAD_LIM = 1e6


def host_samples(haloes, data):
    """Select the same branches for all methods at the final snapshot."""
    selected = np.zeros(data.n_sub, dtype=bool)
    selected[data.targets] = True
    selected[0] = False
    mpeak = data.hist["mpeak_pre"]
    rvir = data.rs["rvir"][0, -1]
    mp = data.param["mp"] / data.param["h100"]
    samples = []
    for h, name, ls, valid in [
        (haloes, data.candidate, "-", haloes["ok"][:, -1]),
        (data.rs, "Rockstar", "--", data.sf["ok_rs"][:, -1]),
        (data.sf, "Symfind-1", ":", data.sf["ok"][:, -1]),
    ]:
        # The reference uses unprocessed bound masses and corrected Rockstar
        # validity from read_cores, exposed by read_symfind as these fields.
        mass = (h["m_raw"] if h is data.sf else h["m"])[:, -1]
        radius = np.linalg.norm(h["x"][:, -1], axis=1) / rvir
        ok = (selected & valid & np.isfinite(mass) & (mass > 0) &
              np.isfinite(mpeak) & (mpeak > 0) & np.isfinite(radius))
        samples.append((name, ls, radius, mpeak / mp, mass, ok))
    return samples


class MassFunction(BasePlotter):
    """Per-host version of core_tests.mass_function, using pre-infall Mpeak."""

    def finish(self, haloes, data, output_dir, suffix):
        fig, (ax, rat) = plt.subplots(
            2, sharex=True, gridspec_kw={"height_ratios": [3, 1.5]})
        cuts = [(1, "r"), (0.5, "o"), (0.25, "b")]
        mpeak = data.hist["mpeak_pre"]
        mu = mpeak / data.rs["m"][0, -1]
        mu_eval = np.logspace(-5, np.log10(0.2), 200)
        samples = host_samples(haloes, data)
        counts = {}
        for name, ls, radius, _, mass, valid in samples:
            for cut, color in cuts:
                ok = (valid & (radius < cut) &
                      (mpeak < SHMF_LIM * mass))
                values = np.sort(mu[ok])
                # N(>mu) uses the paper's strict, decreasing rank convention.
                ranks = np.arange(len(values))[::-1]
                positive = ranks > 0
                ax.plot(values[positive], ranks[positive], ls=ls, c=pc(color))
                counts[name, cut] = (len(values) -
                                     np.searchsorted(values, mu_eval,
                                                     side="right"))

        for name, ls, *_ in samples:
            if name == "Rockstar":
                continue
            for cut, color in cuts:
                num = counts[name, cut]
                den = counts["Rockstar", cut]
                ok = (num > 10) & (den > 10)
                rat.plot(mu_eval[ok], num[ok] / den[ok], ls=ls, c=pc(color))

        for cut, color in cuts:
            label = (r"$r < R_{\rm vir}$" if cut == 1 else
                     r"$r < R_{\rm vir}/%d$" % round(1 / cut))
            ax.plot([], [], c=pc(color), label=label)
        for name, ls, *_ in samples:
            ax.plot([], [], ls=ls, c=pc("a"), label=r"${\rm %s}$" % name)
        ax.set(xscale="log", yscale="log", xlim=(1e-5, 0.2),
               ylim=(0.1, 2e3), ylabel=r"$N(>m_{\rm peak}/M_{\rm vir})$")
        rat.axhline(1, ls="--", c=pc("k"), lw=1)
        rat.set(xlabel=r"$\mu=m_{\rm peak}/M_{\rm vir}$",
                ylabel=r"$N/N_{\rm Rock}$")
        ax.legend(loc="lower left", fontsize=12)
        fig.subplots_adjust(hspace=0.1)
        fig.savefig(output_dir / ("mass_function_%s.png" % suffix))
        plt.close(fig)


class RadialCDF(BasePlotter):
    """Per-host radial CDFs with the paper's peak particle-count cuts."""

    def finish(self, haloes, data, output_dir, suffix):
        fig, (ax, rat) = plt.subplots(
            2, sharex=True, gridspec_kw={"height_ratios": [3, 1.5]})
        cuts = [(4.5, "r"), (3.5, "o"), (2.5, "b")]
        samples = host_samples(haloes, data)
        mpeak = data.hist["mpeak_pre"]
        for name, ls, radius, npeak, mass, valid in samples:
            for power, color in cuts:
                ok = (valid & (radius > 0) & (radius < 1) &
                      (npeak > 10**power) & (mpeak < RAD_LIM * mass))
                r = np.sort(radius[ok])
                if len(r) == 0:
                    continue
                cdf = np.arange(len(r)) / len(r)
                ax.plot(r, cdf, ls=ls, c=pc(color))
                # RCT comparison fit copied from core_tests.rct_cdf_fit.
                log_r = np.log10(r)
                fit = 10**(-0.14340697*log_r**4 - 0.61043872*log_r**3 -
                           1.67231339*log_r**2 + 0.6528787*log_r)
                rat.plot(r, cdf / fit, ls=ls, c=pc(color))

        for power, color in cuts:
            ax.plot([], [], c=pc(color),
                    label=r"$n_{\rm peak} > 10^{%.1f}$" % power)
        cuts_legend = ax.legend(loc="upper left", fontsize=14)
        for name, ls, *_ in samples:
            ax.plot([], [], ls=ls, c=pc("a"), label=r"${\rm %s}$" % name)
        # Keep the method legend separate from the resolution cuts.
        handles, labels = ax.get_legend_handles_labels()
        ax.legend(handles[-3:], labels[-3:], loc="lower right", fontsize=14)
        ax.add_artist(cuts_legend)
        ax.set(xlim=(0, 1), ylim=(0, 1.1),
               ylabel=r"${\rm CDF}(<r/R_{\rm vir})$")
        rat.axhline(1, ls="--", c=pc("k"), lw=1.5)
        rat.set(ylim=(0.5, 2.75), xlabel=r"$r/R_{\rm vir}$",
                ylabel=r"${\rm CDF}/{\rm CDF}_{\rm RCT}$")
        fig.subplots_adjust(hspace=0.1)
        fig.savefig(output_dir / ("radial_cdf_%s.png" % suffix))
        plt.close(fig)

# AI-GENERATED-END
