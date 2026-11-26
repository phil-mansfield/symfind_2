# AI-GENERATED-BEGIN: v=1; task="plot subhalo energy distributions"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Plot particle energies and bound-particle speed CDFs at sampled snapshots."""

import argparse
from pathlib import Path

import h5py
import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np
import palette
from palette import pc
from scipy.special import ndtr
import symlib


METHODS = (
    ("tree", r"${\rm Tree,\ no\ iteration}$", "b"),
    ("tree_iter", r"${\rm Tree,\ converged}$", "r"),
    ("spherical", r"${\rm Spherical,\ no\ iteration}$", "g"),
    ("spherical_iter", r"${\rm Spherical,\ converged}$", "p"),
)
ROLES = ("infall", "intermediate", "final")
RADIAL_BINS = (
    (0, 0.5, r"$r<r_{50}/2$", "r"),
    (0.5, 1, r"$r_{50}/2<r<r_{50}$", "o"),
    (1, 2, r"$r_{50}<r<2r_{50}$", "g"),
    (2, 3, r"$2r_{50}<r<3r_{50}$", "b"),
)


def select_subhaloes(selection, available):
    """Select exported catalogue indices, excluding the central host."""
    if selection == "-1":
        return sorted(available)
    selected = list(dict.fromkeys(int(x) for x in selection.split(",")))
    missing = sorted(set(selected) - set(available))
    if missing:
        raise ValueError(f"subhaloes not present in the export: {missing}")
    return selected


def infall_phi_min(group):
    """Find one minimum infall potential across all particles and methods."""
    ok = group["ok"][:].astype(bool)
    phi_min = np.inf
    for method, _, _ in METHODS:
        phi = group[f"phi_{method}"][:]
        valid = ok & np.isfinite(phi)
        if np.any(valid):
            phi_min = min(phi_min, float(phi[valid].min()))
    if not np.isfinite(phi_min) or phi_min >= 0:
        raise ValueError(f"{group.name}: no negative finite infall potential")
    return phi_min


def particle_label(count):
    """Format a bound count in full below 1000, otherwise with three digits."""
    number = str(count)
    if count >= 1000:
        mantissa, exponent = f"{count:.2e}".split("e")
        number = r"%s\times10^{%d}" % (mantissa, int(exponent))
    return r"${\rm Np} = %s$" % number


def plot_snapshot(group, sub, role, r50_infall, r50_current, phi_min, path):
    """Plot valid particles with finite energies and positive radii."""
    radius = group["r"][:] / r50_infall
    kinetic = 0.5 * group["v2"][:]
    ok = group["ok"][:].astype(bool)
    valid = ok & np.isfinite(radius) & (radius > 0) & np.isfinite(kinetic)
    snapshot = int(np.asarray(group.attrs["snapshot"]).item())

    fig, axes = plt.subplots(2, 2, figsize=(14, 14), sharex=True,
                             sharey=True, constrained_layout=True)
    try:
        for panel, (ax, (method, title, color)) in enumerate(
                zip(axes.flat, METHODS)):
            energy = (kinetic + group[f"phi_{method}"][:]) / abs(phi_min)
            selected = valid & np.isfinite(energy)
            ax.scatter(radius[selected], energy[selected], s=3,
                       alpha=0.5, color=pc(color), linewidths=0)
            ax.axvline(r50_current / r50_infall, color=pc("k"),
                       linestyle="--", linewidth=1.5,
                       label=r"${\rm current}\ r_{50}$" if panel == 0 else None)
            ax.axhline(0, color=pc("a"), linestyle=":", linewidth=1.5)
            ax.set(xscale="log", yscale="linear", xlim=(1e-2, 10),
                   ylim=(-1.1, 0.5), title=title)
            bound = group[f"bound_{method}"][:].astype(bool)
            count = np.count_nonzero(bound & ok)
            ax.text(0.05, 0.95, particle_label(count), transform=ax.transAxes,
                    va="top", fontsize=18)
            if panel == 0:
                ax.legend(loc="upper right", fontsize=16)

        for ax in axes[-1, :]:
            ax.set_xlabel(r"$r/r_{50,{\rm infall}}$")
        for ax in axes[:, 0]:
            ax.set_ylabel(r"$E/|\phi_{{\rm min},{\rm infall}}|$")
        fig.suptitle(
            r"${\rm Subhalo}\ %d,\ {\rm %s},\ {\rm snapshot}\ %d$"
            % (sub, role, snapshot))
        fig.savefig(path, dpi=150)
    finally:
        plt.close(fig)
    print(f"Wrote {path}", flush=True)


def catalogue_r50(catalogue, sub, snap):
    halo = catalogue[sub, snap]
    r50 = float(halo["r_half"])
    if not halo["ok"] or not np.isfinite(r50) or r50 <= 0:
        raise ValueError(
            f"subhalo {sub} snapshot {snap}: invalid Symfind r50 {r50}")
    return r50


def empirical_cdf(values):
    """Return a right-continuous empirical CDF for nonnegative values."""
    values = np.sort(values)
    if len(values) == 0:
        return np.array([]), np.array([])
    return np.r_[0, values], np.arange(len(values) + 1) / len(values)


def gaussian_cdf(x, values):
    """Match the sample mean and unbiased variance, if both are defined."""
    if len(values) < 2:
        return None
    sigma = np.std(values, ddof=1)
    if not np.isfinite(sigma) or sigma <= 0:
        return None
    return ndtr((np.asarray(x) - np.mean(values)) / sigma)


def plot_cdfs(group, sub, role, r50, output):
    """Plot speed and squared-speed CDFs of each method's bound particles."""
    radius = group["r"][:] / r50
    v2 = group["v2"][:]
    valid = group["ok"][:].astype(bool)
    valid &= np.isfinite(radius) & (radius >= 0)
    valid &= np.isfinite(v2) & (v2 >= 0)
    snapshot = int(np.asarray(group.attrs["snapshot"]).item())

    for name, values, xlabel in (
        ("v", np.sqrt(v2),
         r"$|v-v_{\rm halo}|\ ({\rm km\,s^{-1}})$"),
        ("v2", v2,
         r"$|v-v_{\rm halo}|^2\ ({\rm km^2\,s^{-2}})$"),
    ):
        fig, axes = plt.subplots(2, 2, figsize=(14, 14), sharex=True,
                                 sharey=True, constrained_layout=True)
        try:
            comparisons = []
            for ax, (method, title, _) in zip(axes.flat, METHODS):
                bound = group[f"bound_{method}"][:].astype(bool)
                for lower, upper, label, color in RADIAL_BINS:
                    # Preserve the requested strict radial boundaries;
                    # the innermost bin also includes particles at r=0.
                    inside = (radius < upper)
                    inside &= (radius >= 0 if lower == 0 else radius > lower)
                    selected = valid & bound & inside
                    bin_values = values[selected]
                    x, y = empirical_cdf(bin_values)
                    ax.step(x, y, where="post", color=pc(color),
                            label=label, linewidth=3)
                    comparisons.append((ax, color, bin_values))
                ax.set(title=title, xscale="linear", yscale="linear",
                       ylim=(0, 1))
                ax.legend(loc="lower right", fontsize=14)

            # Autoscale after all four methods contribute to the shared axis.
            axes[0, 0].set_xlim(left=0)
            grid = np.linspace(*axes[0, 0].get_xlim(), 512)
            for ax, color, bin_values in comparisons:
                gaussian = gaussian_cdf(grid, bin_values)
                if gaussian is not None:
                    ax.plot(grid, gaussian, color=pc(color),
                            linestyle="--", linewidth=1.5)
            for ax in axes[-1, :]:
                ax.set_xlabel(xlabel)
            for ax in axes[:, 0]:
                ax.set_ylabel(r"${\rm Cumulative\ probability}$")
            fig.suptitle(
                r"${\rm Subhalo}\ %d,\ {\rm %s},\ {\rm snapshot}\ %d$"
                % (sub, role, snapshot))
            path = output / f"cdf_{name}_{role}_snap_{snapshot:03d}.png"
            fig.savefig(path, dpi=150)
        finally:
            plt.close(fig)
        print(f"Wrote {path}", flush=True)


def plot_host(args, host):
    sim_dir = Path(symlib.get_host_directory(
        str(args.base.expanduser()), args.suite, host))
    path = args.data_dir / args.suite / f"{sim_dir.name}.hdf5"
    output = args.plots_dir / args.suite / sim_dir.name

    # The exporter publishes this path only after closing the complete file.
    with h5py.File(path, "r") as data:
        source = Path(bytes(data.attrs["simulation_directory"]).decode())
        if source.resolve() != sim_dir.resolve():
            raise ValueError(f"{path}: exported from {source}, not {sim_dir}")
        available = [int(name.removeprefix("subhalo_")) for name in data
                     if name.startswith("subhalo_")]
        selected = select_subhaloes(args.subhaloes, available)
        catalogue, _ = symlib.read_symfind(str(sim_dir))

        for sub in selected:
            group = data[f"subhalo_{sub}"]
            infall = int(np.asarray(group["infall"].attrs["snapshot"]).item())
            r50_infall = catalogue_r50(catalogue, sub, infall)
            phi_min = infall_phi_min(group["infall"])
            target = output / f"subhalo_{sub}"
            target.mkdir(parents=True, exist_ok=True)
            for role in ROLES:
                snapshot = group[role]
                snap = int(np.asarray(snapshot.attrs["snapshot"]).item())
                r50_current = catalogue_r50(catalogue, sub, snap)
                scatter = target / f"scatter_{role}_snap_{snap:03d}.png"
                plot_snapshot(snapshot, sub, role, r50_infall, r50_current,
                              phi_min, scatter)
                plot_cdfs(snapshot, sub, role, r50_current, target)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("base", type=Path, help="simulation base directory")
    parser.add_argument("suite", help="simulation suite")
    parser.add_argument("host", type=int, help="suite index, or -1 for all")
    parser.add_argument("subhaloes", help="index, comma-separated list, or -1")
    parser.add_argument("--data-dir", type=Path,
                        default=Path("test_data/energy_distribution"))
    parser.add_argument("--plots-dir", type=Path,
                        default=Path("plots/energy_distribution"))
    args = parser.parse_args(argv)
    count = symlib.n_hosts(args.suite)
    if args.host < -1 or args.host >= count:
        parser.error(f"host must be -1 or in [0,{count})")
    palette.configure(usetex=True)
    hosts = range(count) if args.host == -1 else [args.host]
    for host in hosts:
        plot_host(args, host)


if __name__ == "__main__":
    main()
# AI-GENERATED-END
