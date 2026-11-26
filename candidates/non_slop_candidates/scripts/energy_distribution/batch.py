# AI-GENERATED-BEGIN: v=1; task="queue energy exports by subhalo mass"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
"""Export smaller subhaloes concurrently, then the largest in ascending mass."""

import argparse
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import subprocess
import time

import symlib


METHODS = "tree,tree_iter,spherical,spherical_iter"


def selection(value, count):
    if value == "-1":
        return list(range(1, count))
    indices = list(dict.fromkeys(int(x) for x in value.split(",")))
    if not indices or any(i < 1 or i >= count for i in indices):
        raise ValueError(f"subhalo indices must be in [1, {count})")
    return indices


def run_export(args, root, label, indices):
    output = root / label
    output.mkdir()
    command = [str(args.exporter), "-out", str(output), str(args.base),
               args.suite, str(args.host), ",".join(map(str, indices)), METHODS]
    print(f"{time.ctime()}: starting {label}: {len(indices)} subhaloes",
          flush=True)
    # Each process owns its HDF5 file; each serial tree uses one CPU core.
    env = dict(os.environ, GOMAXPROCS="1")
    with (root / f"{label}.log").open("x") as log:
        subprocess.run(command, stdout=log, stderr=subprocess.STDOUT,
                       env=env, check=True)
    print(f"{time.ctime()}: finished {label}", flush=True)


def run_host(args):
    sim = Path(symlib.get_host_directory(str(args.base), args.suite, args.host))
    haloes, history = symlib.read_symfind(str(sim))
    indices = selection(args.subhaloes, len(haloes))
    indices.sort(key=lambda i: (float(history["mpeak_pre"][i]), -i),
                 reverse=True)
    largest = indices[:5]
    smaller = indices[5:]
    chunks = [smaller[i::args.workers] for i in range(args.workers)]
    chunks = [chunk for chunk in chunks if chunk]
    root = args.out / args.suite / sim.name
    root.mkdir(parents=True, exist_ok=False)
    plan = {"simulation": str(sim), "mass_field": "mpeak_pre",
            "methods": METHODS.split(","), "workers": args.workers,
            "smaller_batches": chunks, "largest_order": largest[::-1]}
    (root / "plan.json").write_text(json.dumps(plan, indent=2) + "\n")
    print(f"{time.ctime()}: {sim}: {len(smaller)} smaller subhaloes, "
          f"then {largest[::-1]}", flush=True)
    # Do not begin the largest objects unless every smaller batch succeeds.
    with ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = [pool.submit(run_export, args, root, f"batch_{i:02d}", chunk)
                   for i, chunk in enumerate(chunks)]
        for future in futures:
            future.result()
    (root / "smaller.complete").write_text(time.ctime() + "\n")
    for sub in largest[::-1]:
        run_export(args, root, f"subhalo_{sub}", [sub])
    (root / "all.complete").write_text(time.ctime() + "\n")
    print(f"{time.ctime()}: all exports complete for {sim}", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--exporter", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    parser.add_argument("--workers", type=int, default=1)
    parser.add_argument("base", type=Path)
    parser.add_argument("suite")
    parser.add_argument("host", type=int, help="host index, or -1 for all")
    parser.add_argument("subhaloes", help="index, comma-separated list, or -1")
    args = parser.parse_args()
    args.base = args.base.expanduser().resolve()
    args.out = args.out.expanduser().resolve()
    args.exporter = args.exporter.expanduser().resolve(strict=True)
    count = symlib.n_hosts(args.suite)
    if args.workers < 1 or args.host < -1 or args.host >= count:
        parser.error("workers must be positive and host must be -1 or valid")
    hosts = range(count) if args.host == -1 else [args.host]
    for host in hosts:
        args.host = host
        run_host(args)


if __name__ == "__main__":
    main()
# AI-GENERATED-END
