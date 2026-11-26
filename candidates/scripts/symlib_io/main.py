# AI-GENERATED-BEGIN: v=1; task="demonstrate symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
"""Print Python equivalents of main.go for MWest/Halo004.

SYMLIB_DATA_DIR overrides the data directory. SYMLIB_PYTHON_ROOT overrides
the sibling symphony checkout. Positions/velocities may differ from Go within
the printed quantization widths because decompression uses different RNGs.
"""

import math
import os
from pathlib import Path
import struct
import sys


def number(value):
    if math.isnan(value):
        return "NaN"
    if math.isinf(value):
        return "+Inf" if value > 0 else "-Inf"
    return f"{value:.6g}"


def vector(values):
    return "[" + " ".join(number(value) for value in values) + "]"


def quantization(part, snap, halo, field):
    """Python has no Accuracy method; read this smooth block's stored bounds."""
    import numpy as np

    info = part.part_info
    retained = np.flatnonzero(~info.hist_false["false_selection"])
    raw_halo = retained[halo]
    file_index = info.part_hd.file_idxs[raw_halo]
    path = (Path(part.sim_dir) / "particles" / f"snap_{snap:03d}" /
            f"{field}.{file_index}.dat")
    with path.open("rb") as stream:
        stream.seek(info.tags.halo_offset(snap, raw_halo))
        count = struct.unpack("q", stream.read(8))[0]
        assert count > 0
        lo = np.array(struct.unpack("fff", stream.read(12)))
        hi = np.array(struct.unpack("fff", stream.read(12)))
    factor = (part.scale[snap] * 1000 / part.params["h100"]
              if field == "x" else math.sqrt(part.scale[snap]))
    return (hi - lo) / 65535 * factor


def main():
    python_root = os.environ.get("SYMLIB_PYTHON_ROOT")
    if python_root is None:
        python_root = Path(__file__).resolve().parents[3].parent / "symphony"
    sys.path.insert(0, str(python_root))
    import symlib

    directory = os.environ.get(
        "SYMLIB_DATA_DIR", "/Users/phil/data/ZoomIns/MWest/Halo004")
    snap, halo, mode = 180, 12, "smooth"
    print("Data directory:", directory)
    print(f"Selection: snap={snap} halo={halo} mode={mode}")

    for finder, reader in (("RCT", symlib.read_rockstar),
                           ("Symfind-1", symlib.read_symfind)):
        haloes, history = reader(directory)
        print(f"ReadHaloes({finder}): haloes={len(haloes)} "
              f"snapshots={haloes.shape[1]}")
        h = haloes[halo, snap]
        print("  Ok:", str(bool(h["ok"])).lower())
        if h["ok"]:
            print("  X:", vector(h["x"]))
            print("  V:", vector(h["v"]))
            # The Go interface explicitly selects raw Symfind mass.
            mass = h["m_raw"] if finder == "Symfind-1" else h["m"]
            print("  M:", number(mass))
            if finder == "Symfind-1":
                r50 = h["r_half"]
            else:
                # Rockstar's radius is supplied by the Symfind catalogue.
                sf = symlib.read_symfind(directory)[0][halo, snap]
                r50 = (sf["r_half_rs"] if sf["ok"] and not sf["is_err_rs"]
                       else math.nan)
            print("  R50:", number(r50))
        hist = history[halo]
        print(f"  History: MpeakPre={number(hist['mpeak_pre'])} "
              f"InfallSnap={hist['first_infall_snap']}")

    energy_file = Path(directory) / "particles" / f"snap_{snap:03d}" / "E.dat"
    part = symlib.Particles(directory, include=["E"] if energy_file.exists() else [])
    print("NewParticles: ready")
    print("Count:", part.count(snap=snap, halo=halo, mode=mode))
    row = part.read(snap, halo=halo, mode=mode)
    print(f"Read: {len(row)} particles; first {min(3, len(row))} follow")
    for i, p in enumerate(row[:3]):
        print(f"  [{i}] ID={p['id']} Ok={str(bool(p['ok'])).lower()} "
              f"Smooth={str(bool(p['smooth'])).lower()}")
        print("    X:", vector(p["x"]))
        print("    V:", vector(p["v"]))
        print("    E:", number(p["E"]) if energy_file.exists() else "NaN")
    cores = part.core_indices(snap=snap, halo=halo, mode=mode)
    print(f"CoreIndices: n={len(cores)} first=[" +
          " ".join(str(index) for index in cores[:8]) + "]")
    for field in ("x", "v"):
        print(f"Accuracy({field}):", vector(quantization(part, snap, halo, field)))

    # Python stores these fields directly rather than exposing Go's setters.
    if len(row) > 0:
        p = row[0].copy()
        p["id"] += 1
        p["ok"] = not p["ok"]
        p["smooth"] = not p["smooth"]
        print(f"Setters on copy: ID={p['id']} Ok={str(bool(p['ok'])).lower()} "
              f"Smooth={str(bool(p['smooth'])).lower()}")


if __name__ == "__main__":
    main()
# AI-GENERATED-END
