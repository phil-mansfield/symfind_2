# Go symlib contributor instructions

## Contract and Python reference

- Go doc comments define the interface contract. Python supplies reference
  behavior, with deliberate differences documented in the reference generators.
- The local Python reference is
  `/Users/phil/code/src/github.com/phil-mansfield/symphony/symlib`.
- Ordinary Go tests consume frozen reference results and must not require
  Python at test time.
- Preserve the oracle exceptions documented in `testdata/generate_util.py` and
  `testdata/generate_io.py`. Do not copy known Python bugs or silently modify
  the Python library.

## Frozen references and real data

- Regenerate reference results explicitly. Record Python source revisions and
  hashes, generator hashes, and input-file checksums with the results.
- Never regenerate expectations merely to make a failing test pass.
- Use `SYMLIB_DATA_DIR` to select the real-data integration-test directory.
  The reference halo is `/Users/phil/data/ZoomIns/MWest/Halo004`.
- Skip real-data integration tests when `SYMLIB_DATA_DIR` is unset. When it is
  explicitly configured, missing files or mismatched input checksums must fail
  the tests rather than cause a skip.

## Quantization comparisons

- Compare particle IDs, ordering, and flags before comparing coordinates.
- Coordinate tolerances must use independently derived, per-coordinate
  source-block quantization widths plus floating-point rounding allowances.
  Do not use the Go `Accuracy` result as the sole source of comparison
  tolerances.
- `Accuracy` reports full quantization-bin widths for the smoothly accreted
  particle component.

## Manual examples and validation

- Keep the paired Go/Python stdout examples synchronized when interfaces
  change. Their locations relative to the repository root are
  `candidates/scripts/symlib_util/` and `candidates/scripts/symlib_io/`.
- Run these commands from `candidates/non_slop_candidates/`:

  ```sh
  go test ./symlib
  go test -race ./symlib
  go vet ./symlib
  SYMLIB_DATA_DIR=/Users/phil/data/ZoomIns/MWest/Halo004 go test ./symlib
  ```
