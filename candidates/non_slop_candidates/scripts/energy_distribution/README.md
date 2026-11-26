# Energy distributions

`main.go` writes particle radii, specific gravitational potentials, and squared
relative speeds for selected subhaloes. It uses `potential.go` and Go `symlib`
for calculations and input, and Chimera's `hdf5` package for output.
`plot.py` reads those files with `h5py` and makes energy-versus-radius plots
and bound-particle speed CDFs.

Run from `candidates/non_slop_candidates/`:

```sh
go run ./scripts/energy_distribution \
    -out test_data/energy_distribution/selected \
    ~/data/ZoomIns MWest 0 13,14,23,42,97,129,183,335,366 \
    tree,tree_iter,spherical,spherical_iter
```

The main Halo004 sample is `13,14,23,42,97,129,183,335,366`.
The three most massive subhaloes are exported separately in the order `3,2,1`:

```sh
go run ./scripts/energy_distribution \
    -out test_data/energy_distribution/massive \
    ~/data/ZoomIns MWest 0 3,2,1 tree,tree_iter,spherical,spherical_iter
```

The full selection is
`1,2,3,13,14,23,42,97,129,183,335,366`. The main-sample command writes
`test_data/energy_distribution/selected/MWest/Halo004.hdf5`; the massive-halo
command writes `test_data/energy_distribution/massive/MWest/Halo004.hdf5`.

Arguments are `BASE SUITE HOST SUBHALOS METHODS`:

- `HOST` is the zero-based **suite index**, not the number in the directory
  name: `MWest 0` selects `Halo004`. Use `-1` for all hosts in the suite.
- `SUBHALOS` accepts one catalogue index, a comma-separated list, or `-1`
  for all subhaloes. Index 0 is the central host and is excluded.
- `METHODS` accepts any comma-separated subset of `tree`, `tree_iter`,
  `spherical`, and `spherical_iter`. The plain methods evaluate all valid
  particles once; `_iter` methods use the energies returned by unbinding to
  convergence, subtracting kinetic energy to recover the potential. Removed
  particles receive `+Inf`. Only this subhalo's particles source the potential.
  Tree settings use the library defaults.

The script holds Symfind-1 positions and velocities fixed. Each subhalo is
sampled at `History.InfallSnap`, the last snapshot with Symfind `Ok=true`, and
the integer midpoint `(infall + final)/2`, rounded down. It fails explicitly
if a requested centre is unavailable. Coincident snapshot numbers are kept
under their distinct sampling names.

Output defaults to `test_data/energy_distribution/<suite>/<host>.hdf5`.
Pass `-out DIR` **before** the five arguments to change the output directory.
Existing files are never overwritten. A file is published only after the
entire host finishes successfully; an error stops processing further hosts.

## Batch queue

`batch.py` runs the selected subhaloes in two stages: all except the five
largest by pre-infall peak mass, followed by those five from least to most
massive. The first stage distributes subhaloes across independent exporter
processes. Each process writes a separate HDF5 file, avoiding concurrent HDF5
writes. The second stage starts only if every first-stage batch succeeds.

```sh
go build -o /private/tmp/symfind-energy-export ./scripts/energy_distribution
PYTHONPATH=/Users/phil/code/src/github.com/phil-mansfield/symphony \
    python -u scripts/energy_distribution/batch.py \
    --exporter /private/tmp/symfind-energy-export \
    --out test_data/energy_distribution/batch --workers 8 \
    ~/data/ZoomIns MWest 0 -1
```

The runner uses Python symlib for catalogue selection and the compiled Go
exporter for all particle calculations. `HOST=-1` selects all suite hosts;
the subhalo selection accepts an index, comma-separated list, or `-1`.
Each `<out>/<suite>/<host>/` directory contains `plan.json`, per-batch logs,
and exporter directories such as `batch_00/<suite>/<host>.hdf5` and
`subhalo_5/<suite>/<host>.hdf5`. Existing host output directories cause an
error. `smaller.complete` and `all.complete` record successful stage exits.

## HDF5 contents

Each `/subhalo_<index>/{infall,intermediate,final}` group contains parallel
one-dimensional arrays in symlib's `"all"` particle order:

| Dataset | Meaning |
| --- | --- |
| `id` | Particle ID (`uint64`) |
| `ok`, `smooth` | Original particle flags (`uint8`, 0 or 1) |
| `r` | `\|x - x_halo\|` in physical kpc (`float64`) |
| `v2` | `\|v - v_halo\|²` in (km/s)² (`float64`), without a factor of 1/2 |
| `phi_<method>` | Specific potential in (km/s)² (`float64`), zero at infinity; `+Inf` for particles removed by iterative methods |
| `bound_<method>` | Bound classification (`uint8`); one evaluation for plain methods, converged mask for iterative methods |

Each snapshot group also contains `fraction_tree_iter` and
`fraction_spherical_iter` for the selected iterative methods. These `float64`
arrays store `IterativeStats.Fraction`: one bound fraction per iteration,
including the terminating iteration, relative to the initial valid particle
count. Empty input records `[0]`. These arrays are indexed by iteration,
not particle; plain methods do not write fraction datasets.

Particles with `Ok=false` remain in the arrays, with NaN derived values and
bound flags of zero; they contribute no source mass. Valid particles removed
by unbinding retain their radii and squared speeds, with `+Inf` potentials.
An empty remnant produces `+Inf` potentials at all valid particles.

Snapshot attributes record the snapshot index, scale factor, and fixed halo
position and velocity relative to the host. File attributes record the input
directory, suite, host index, particle mass in solar masses, and comoving
softening in kpc. The script divides symlib's `mp` and `eps` by `h100` before
calling the potential routines; physical softening is `eps_ckpc * a`.

Spherical potentials include each retained particle's own shell; tree
potentials exclude self pairs. This difference follows `potential.go` and
also applies during unbinding.

## Plotting

After the export completes, run from `candidates/non_slop_candidates/`:

```sh
python scripts/energy_distribution/plot.py \
    --data-dir test_data/energy_distribution/selected \
    ~/data/ZoomIns MWest 0 13,14,23,42,97,129,183,335,366
```

The Python environment must provide `symlib`, `palette`, `h5py`, NumPy,
SciPy, and Matplotlib. Put your local Python symlib checkout on `PYTHONPATH`
if it is not installed. Rendering requires LaTeX and dvipng; `palette` uses
`usetex=True`.

The four-panel figures use `figsize=(14, 14)`, with tree methods in the top
row and spherical methods below. Every panel scatters
`E/abs(phi_min)` against `r/r50_infall`, where `E = 0.5*v2 + phi` and
`phi_min` is the minimum finite infall potential across all valid particles
and all four methods. This single normalization is reused for every method
and snapshot of that subhalo. The fixed limits are `[0.01, 10]` on the
logarithmic x-axis and `[-1.1, 0.5]` on the linear y-axis.

Both radii come from the Symfind catalogue. A dashed vertical line marks the
current `r50/r50_infall` in every panel, with its legend only in the first
panel; a dotted horizontal line marks zero energy. Each panel's `Np` is its
method's total bound-particle count, including particles outside the visible
range. Counts below 1000 are written in full; larger counts use scientific
notation with three significant figures. Scatter points use `s=3` and
`alpha=0.5`. Particles with finite energy and positive radius are scattered.
Particles removed by iterative methods have `+Inf` energy and are omitted
from those panels. The fixed axis limits clip particles outside the displayed
range. Existing exports retain their saved energies; rerun the exporter to
use the new iterative convention.

Two additional four-panel figures show the empirical CDFs of
`|v-v_halo|` in km/s and `|v-v_halo|^2` in (km/s)^2. Each panel corresponds
to one method and uses that method's saved bound mask. Four curves select
`r < r50/2`, `r50/2 < r < r50`, `r50 < r < 2*r50`, and
`2*r50 < r < 3*r50`, using the **current Symfind r50**. Boundaries are
strict as written, with `r=0` included in the first bin. Each nonempty bin
is normalized independently to one; empty bins have no CDF curve. Both axes
are linear, with a shared speed range across the four methods at each snapshot.
Empirical CDFs use linewidth 3. Same-colour dashed Gaussian CDFs use
linewidth 1.5 and match each bin's mean and sample variance (`ddof=1`),
separately for speed and squared speed. These are ordinary, untruncated
Gaussian CDFs. Overlays are omitted for bins with fewer than two particles
or zero variance.

CDF legends identify the four radial bins. Compare the empirical and
Gaussian curves visually to assess agreement.

Plots are PNGs under
`plots/energy_distribution/<suite>/<host>/subhalo_<index>/`, three per
sampled snapshot. Filenames begin with `scatter_` for energy versus radius,
`cdf_v_` for speed CDFs, and `cdf_v2_` for squared-speed CDFs, followed by
`<infall|intermediate|final>_snap_<snapshot>.png`. For example,
`cdf_v_infall_snap_173.png`. Select types with the shell globs `scatter_*`,
`cdf_v_*`, and `cdf_v2_*`. Use `--plots-dir DIR` to change the output root.
Host and subhalo selection follow the exporter conventions; subhalo `-1` selects all
groups present in the exported file. All four potential methods must be
present.
