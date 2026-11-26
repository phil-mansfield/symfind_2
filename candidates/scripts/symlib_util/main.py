# AI-GENERATED-BEGIN: v=1; task="test symlib utility interface"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
"""Print Python equivalents of main.go, using the same labels and precision.

SYMLIB_DATA_DIR optionally overrides MWest/Halo004. SYMLIB_PYTHON_ROOT may
point to a checkout containing Python's symlib; otherwise the sibling symphony
checkout is used. Run from any working directory.
"""

import os
from pathlib import Path
import sys


def main():
    python_root = os.environ.get("SYMLIB_PYTHON_ROOT")
    if python_root is None:
        python_root = Path(__file__).resolve().parents[3].parent / "symphony"
    sys.path.insert(0, str(python_root))
    import symlib
    from symlib import lib

    base = "/Users/phil/data/ZoomIns"
    directory = os.environ.get("SYMLIB_DATA_DIR", base + "/MWest/Halo004")

    print("NSims(MWest):", symlib.n_hosts("MWest"))
    print("SimDir by index:", symlib.get_host_directory(base, "MWest", 0))
    print("SimDir by name:",
          symlib.get_host_directory(base, "MWest", "Halo004"))
    print("Data directory:", directory)
    print("SuiteName:", lib.halo_dir_to_suite_name(os.path.normpath(directory)))
    print("HaloName:", os.path.basename(os.path.normpath(directory)))

    a = symlib.scale_factors(directory)
    print(f"ScaleFactors: n={len(a)} first={a[0]:.12g} "
          f"middle={a[len(a)//2]:.12g} last={a[-1]:.12g}")

    param = symlib.simulation_parameters(directory)
    for name in ("H0", "Om0", "Ob0", "sigma8", "ns", "mp", "eps", "h100"):
        print(f"Param({name}): {param[name]:.12g}")
    # Python documents n_snap but omits the dictionary entry. Phil specified
    # len(scale_factors(directory)) as the Go parameter's expected value.
    print("Param(n_snap):", len(a))
    print("Param(flat):", str(param["flat"]).lower())


if __name__ == "__main__":
    main()
# AI-GENERATED-END
