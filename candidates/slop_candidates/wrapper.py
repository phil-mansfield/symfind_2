# AI-GENERATED-BEGIN: v=1; task="Python Candidate bridge"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
"""ctypes bridge for the Go candidate implementations.

Build from the repository root with, for example::

    go build -buildmode=c-shared -o candidates/libcandidates.dylib \
        candidates/wrapper.go

Use ``libcandidates.so`` on Linux. Call ``load_library(path)`` first if the
library is elsewhere. The candidate registry lives as long as the library is
loaded in this Python process.
"""

import ctypes as ct
import json
from pathlib import Path
import sys

import numpy as np


class _CParticles(ct.Structure):
    _fields_ = [
        ("x", ct.POINTER(ct.c_float)),
        ("v", ct.POINTER(ct.c_float)),
        ("id", ct.POINTER(ct.c_int64)),
        ("smooth", ct.POINTER(ct.c_uint8)),
        ("n", ct.c_int64),
    ]


class _CResult(ct.Structure):
    _fields_ = [
        ("x", ct.c_double * 3),
        ("v", ct.c_double * 3),
        ("m", ct.c_double),
        ("r50", ct.c_double),
        ("is_merged", ct.c_int32),
        ("ok", ct.c_int32),
        ("names", ct.POINTER(ct.c_char_p)),
        ("particles", ct.POINTER(_CParticles)),
        ("n_sets", ct.c_int64),
    ]


_library = None
_library_path = None


def load_library(path=None):
    """Load a previously built Candidate shared library once per process."""
    global _library, _library_path
    if path is None and _library is not None:
        return _library
    if path is None:
        suffix = ".dylib" if sys.platform == "darwin" else ".so"
        path = Path(__file__).with_name("libcandidates" + suffix)
    path = Path(path).resolve()
    if _library is not None:
        if path != _library_path:
            raise RuntimeError(
                "a different Candidate library is already loaded")
        return _library

    lib = ct.CDLL(str(path))
    lib.CandidateInit.argtypes = [ct.c_char_p, ct.c_int64, ct.c_char_p,
                                  ct.POINTER(ct.c_int64), ct.c_int64]
    lib.CandidateInit.restype = ct.c_void_p
    lib.CandidateRun.argtypes = [ct.c_char_p, ct.c_int64, ct.c_char_p,
                                 ct.POINTER(ct.c_float),
                                 ct.POINTER(ct.c_float),
                                 ct.POINTER(ct.c_int64),
                                 ct.POINTER(ct.c_uint8), ct.c_int64,
                                 ct.POINTER(ct.c_void_p)]
    lib.CandidateRun.restype = ct.POINTER(_CResult)
    lib.CandidateDelete.argtypes = [ct.c_char_p, ct.c_int64]
    lib.CandidateDelete.restype = ct.c_void_p
    lib.CandidateValid.argtypes = [ct.c_char_p]
    lib.CandidateValid.restype = ct.c_int32
    lib.CandidateFreeResult.argtypes = [ct.POINTER(_CResult)]
    lib.CandidateFreeResult.restype = None
    lib.CandidateFreeString.argtypes = [ct.c_void_p]
    lib.CandidateFreeString.restype = None
    _library, _library_path = lib, path
    return lib


def _config_json(config):
    """Convert a flat name-to-values dict to the Go Config's typed maps."""
    if config is None:
        config = {}
    if not isinstance(config, dict):
        raise TypeError("config must be a dict mapping names to values")

    grouped = {"Ints": {}, "Floats": {}, "Bools": {}}
    for name, value in config.items():
        if not isinstance(name, str):
            raise TypeError("config names must be strings")
        values = np.asarray(value)
        if values.ndim > 1:
            raise ValueError("config value %r must be scalar or one-dimensional"
                             % name)
        if values.size == 0 and not isinstance(value, np.ndarray):
            raise ValueError("empty config value %r needs a NumPy dtype" % name)
        values = np.atleast_1d(values)
        if np.issubdtype(values.dtype, np.bool_):
            group = "Bools"
        elif np.issubdtype(values.dtype, np.integer):
            group = "Ints"
            if (values.dtype.kind == "u" and
                    np.any(values > np.iinfo(np.int64).max)):
                raise OverflowError("config value %r exceeds int64" % name)
            values = values.astype(np.int64)
        elif np.issubdtype(values.dtype, np.floating):
            group = "Floats"
            values = values.astype(np.float64)
        else:
            raise TypeError("config value %r must be bool, integer, or float"
                            % name)
        grouped[group][name] = values.tolist()
    return json.dumps(grouped, allow_nan=False).encode("utf-8")


def _name(value):
    """Validate and encode a Candidate name for the C interface."""
    if not isinstance(value, str):
        raise TypeError("candidate name must be a string")
    if "\0" in value:
        raise ValueError("candidate name cannot contain a NUL byte")
    return value.encode("utf-8")


def _id(value):
    """Validate a Candidate ID for the signed 64-bit C interface."""
    if isinstance(value, (bool, np.bool_)) or not isinstance(
            value, (int, np.integer)):
        raise TypeError("candidate ID must be an integer")
    value = int(value)
    if not -(1 << 63) <= value < (1 << 63):
        raise OverflowError("candidate ID exceeds int64")
    return value


def _ids(value, label):
    """Return a contiguous array of signed 64-bit particle IDs."""
    ids = np.asarray(value)
    if ids.ndim != 1 or not np.issubdtype(ids.dtype, np.integer):
        raise ValueError("%s must be a one-dimensional integer array" % label)
    if ids.dtype.kind == "u" and np.any(ids > np.iinfo(np.int64).max):
        raise OverflowError("%s contains an ID exceeding int64" % label)
    return np.ascontiguousarray(ids, dtype=np.int64)


def _vectors(value, label):
    """Return contiguous float32 three-vectors for the C interface."""
    vectors = np.asarray(value)
    if vectors.ndim != 2 or vectors.shape[1] != 3:
        raise ValueError("%s must have shape (N, 3)" % label)
    if not (np.issubdtype(vectors.dtype, np.integer) or
            np.issubdtype(vectors.dtype, np.floating)):
        raise TypeError("%s must contain real numbers" % label)
    return np.ascontiguousarray(vectors, dtype=np.float32)


def _raise_error(lib, ptr):
    """Raise a Go error message and release its C string."""
    if ptr:
        try:
            message = ct.string_at(ptr).decode("utf-8", errors="replace")
        finally:
            lib.CandidateFreeString(ptr)
        raise RuntimeError(message)


def InitCandidate(name, id, config, cores):
    """Create one named candidate for a branch; config is a flat dict."""
    lib = load_library()
    ids = _ids(cores, "cores")
    error = lib.CandidateInit(_name(name), _id(id), _config_json(config),
                              ids.ctypes.data_as(ct.POINTER(ct.c_int64)),
                              len(ids))
    _raise_error(lib, error)


def RunCandidate(name, id, config, part):
    """Run a branch on a dict with x, v, id, and smooth particle arrays.

    Returns a dict with x, v, m, r50, is_merged, ok, names, and particles.
    Each entry in particles is a dict with independent x, v, id, and smooth arrays.
    """
    lib = load_library()
    x = _vectors(part["x"], "particle x")
    v = _vectors(part["v"], "particle v")
    ids = _ids(part["id"], "particle IDs")
    # AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
    smooth = np.asarray(part["smooth"])
    if smooth.ndim != 1 or smooth.dtype != np.dtype(bool):
        raise ValueError("particle smooth must be a one-dimensional bool array")
    if len(x) != len(v) or len(x) != len(ids) or len(x) != len(smooth):
        raise ValueError("particle x, v, id, and smooth arrays must have equal length")
    smooth = np.ascontiguousarray(smooth, dtype=np.uint8)
    # AI-GENERATED-END

    error = ct.c_void_p()
    ptr = lib.CandidateRun(
        _name(name), _id(id), _config_json(config),
        x.ctypes.data_as(ct.POINTER(ct.c_float)),
        v.ctypes.data_as(ct.POINTER(ct.c_float)),
        ids.ctypes.data_as(ct.POINTER(ct.c_int64)),
        smooth.ctypes.data_as(ct.POINTER(ct.c_uint8)), len(ids),
        ct.byref(error))
    _raise_error(lib, error.value)
    if not ptr:
        raise RuntimeError(
            "CandidateRun returned neither a result nor an error")
    try:
        result = ptr.contents
        sets = []
        names = []
        for i in range(result.n_sets):
            source = result.particles[i]
            n = source.n
            if n:
                px = np.ctypeslib.as_array(source.x, shape=(3*n,))
                pv = np.ctypeslib.as_array(source.v, shape=(3*n,))
                pid = np.ctypeslib.as_array(source.id, shape=(n,))
                px = px.copy().reshape(n, 3)
                pv = pv.copy().reshape(n, 3)
                pid = pid.copy()
                smooth_out = np.ctypeslib.as_array(source.smooth, shape=(n,))
                smooth_out = smooth_out.astype(bool)
            else:
                px = np.empty((0, 3), dtype=np.float32)
                pv = np.empty((0, 3), dtype=np.float32)
                pid = np.empty(0, dtype=np.int64)
                smooth_out = np.empty(0, dtype=bool)
            names.append(result.names[i].decode("utf-8"))
            sets.append({"x": px, "v": pv, "id": pid, "smooth": smooth_out})
        return {
            "x": np.array(result.x, dtype=np.float64),
            "v": np.array(result.v, dtype=np.float64),
            "m": result.m,
            "r50": result.r50,
            "is_merged": bool(result.is_merged),
            "ok": bool(result.ok),
            "names": names,
            "particles": sets,
        }
    finally:
        lib.CandidateFreeResult(ptr)


def DeleteCandidate(name, id):
    """Remove a branch's candidate state."""
    lib = load_library()
    error = lib.CandidateDelete(_name(name), _id(id))
    _raise_error(lib, error)


def ValidCandidate(name):
    """Return whether a candidate implementation is registered."""
    return bool(load_library().CandidateValid(_name(name)))
# AI-GENERATED-END
