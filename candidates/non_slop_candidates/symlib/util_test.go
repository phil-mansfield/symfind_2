package symlib

// AI-GENERATED-BEGIN: v=1; task="test symlib utility interface"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// Expectations are frozen by testdata/generate_util.py, not by Go code.
// SYMLIB_DATA_DIR enables the optional real-halo check. It must identify
// the same data as the reference (MWest/Halo004); no absolute path is required.
type utilReference struct {
	Hosts []struct {
		Suite       string
		Count       int
		Directories []string
	}
	Names []struct {
		Path, Suite, Halo string
	}
	Parameters []struct {
		Suite   string
		Floats  map[string]float64
		Missing []string
		Flat    bool
		NSnap   *int `json:"n_snap"`
	}
	Scales []struct {
		Suite  string
		Values []float64
		Error  string
	}
	RealHalo struct {
		ScaleSHA256 string `json:"scale_sha256"`
		Scales      []float64
	} `json:"real_halo"`
}

func readUtilReference(t *testing.T) utilReference {
	t.Helper()
	data, err := os.ReadFile("testdata/util_reference.json")
	if err != nil {
		// A missing reference is a test setup failure, not an optional skip.
		t.Fatalf("Read Python utility reference: %v", err)
	}
	var ref utilReference
	if err := json.Unmarshal(data, &ref); err != nil {
		// Reject malformed frozen expectations before calling the library.
		t.Fatalf("Decode Python utility reference: %v", err)
	}
	return ref
}

// Recover inside each subtest so NYI or unexpected panics do not prevent
// reporting failures for the remaining independent cases.
func utilCase(t *testing.T, name string, fn func(*testing.T)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		defer func() {
			if got := recover(); got != nil {
				// This case must return normally.
				t.Errorf("%s: unexpected panic: %v", name, got)
			}
		}()
		fn(t)
	})
}

func wantUtilPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if got := recover(); got == nil {
			// Invalid inputs must be rejected rather than returning a value.
			t.Error("Invalid utility input: expected panic, but returned normally")
		} else if got == "NYI" {
			// An unimplemented stub does not demonstrate input validation.
			t.Error("Invalid utility input: got NYI panic, want input validation")
		}
	}()
	fn()
}

func TestNSims(t *testing.T) {
	for _, tc := range readUtilReference(t).Hosts {
		utilCase(t, tc.Suite, func(t *testing.T) {
			if got, want := NSims(tc.Suite), tc.Count; got != want {
				// Compare every Python host-table entry.
				t.Errorf("NSims(%q) = %d, want %d", tc.Suite, got, want)
			}
		})
	}
	t.Run("unknown suite", func(t *testing.T) {
		wantUtilPanic(t, func() { NSims("UnknownSuite") })
	})
}

func TestSimDir(t *testing.T) {
	base := t.TempDir()
	for _, tc := range readUtilReference(t).Hosts {
		for i, directory := range tc.Directories {
			for _, halo := range []any{i, filepath.Base(directory)} {
				name := fmt.Sprintf("%s/%T/%v", tc.Suite, halo, halo)
				utilCase(t, name, func(t *testing.T) {
					got := SimDir(base, tc.Suite, halo)
					want := filepath.Join(base, directory)
					if got != want {
						// Check index order, names, and suite directory aliases.
						t.Errorf("SimDir(%q, %q, %v) = %q, want %q",
							base, tc.Suite, halo, got, want)
					}
				})
			}
		}
	}
	utilCase(t, "literal halo name", func(t *testing.T) {
		got := SimDir(base, "MWest", "CustomHalo")
		want := filepath.Join(base, "MWest", "CustomHalo")
		if got != want {
			// Python accepts a literal name without looking it up in a table.
			t.Errorf("SimDir literal halo = %q, want %q", got, want)
		}
	})
	for _, tc := range []struct {
		name string
		halo any
	}{
		{"negative index", -1},
		{"large index", 1000000},
		{"wrong type", 0.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantUtilPanic(t, func() { SimDir(base, "MWest", tc.halo) })
		})
	}
}

func TestPathNames(t *testing.T) {
	for _, tc := range readUtilReference(t).Names {
		for _, op := range []struct {
			name string
			fn   func(string) string
			want string
		}{
			{"SuiteName", SuiteName, tc.Suite},
			{"HaloName", HaloName, tc.Halo},
		} {
			utilCase(t, op.name+"/"+tc.Path, func(t *testing.T) {
				if got := op.fn(tc.Path); got != op.want {
					// Match Python's normalized path components.
					t.Errorf("%s(%q) = %q, want %q",
						op.name, tc.Path, got, op.want)
				}
			})
		}
	}
}

func TestParam(t *testing.T) {
	base := t.TempDir()
	for _, tc := range readUtilReference(t).Parameters {
		dir := filepath.Join(base, tc.Suite, "HaloExample")
		for name, want := range tc.Floats {
			utilCase(t, tc.Suite+"/"+name, func(t *testing.T) {
				var got float64
				Param(dir, name, &got)
				if got != want {
					// Metadata constants should equal their Python values exactly.
					t.Errorf("Param(%q, %q) = %g, want %g",
						dir, name, got, want)
				}
			})
		}
		for _, name := range tc.Missing {
			t.Run(tc.Suite+"/"+name, func(t *testing.T) {
				wantUtilPanic(t, func() {
					var out float64
					Param(dir, name, &out)
				})
			})
		}
		utilCase(t, tc.Suite+"/flat", func(t *testing.T) {
			var got bool
			Param(dir, "flat", &got)
			if want := tc.Flat; got != want {
				// Check the boolean parameter independently of numeric conversion.
				t.Errorf("Param(%q, flat) = %t, want %t", dir, got, want)
			}
		})
		if tc.NSnap != nil {
			utilCase(t, tc.Suite+"/n_snap", func(t *testing.T) {
				var got int
				Param(dir, "n_snap", &got)
				if want := *tc.NSnap; got != want {
					// Phil specified n_snap as the scale-factor count.
					t.Errorf("Param(%q, n_snap) = %d, want %d", dir, got, want)
				}
			})
		}
	}
	dir := filepath.Join(base, "MWest", "Halo004")
	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{"float into int", func() {
			var out int
			Param(dir, "mp", &out)
		}},
		{"int into float", func() {
			var out float64
			Param(dir, "n_snap", &out)
		}},
		{"bool into float", func() {
			var out float64
			Param(dir, "flat", &out)
		}},
		{"unknown parameter", func() {
			var out float64
			Param(dir, "unknown", &out)
		}},
		{"unknown suite", func() {
			var out float64
			Param("UnknownSuite/Halo", "mp", &out)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) { wantUtilPanic(t, tc.fn) })
	}
}

func checkScales(t *testing.T, dir string, want []float64) {
	t.Helper()
	got := ScaleFactors(dir)
	if len(got) != len(want) {
		// Length differences identify the wrong schedule or a truncated read.
		t.Fatalf("ScaleFactors(%q) length = %d, want %d",
			dir, len(got), len(want))
	}
	for i := range want {
		if math.IsNaN(got[i]) || math.IsInf(got[i], 0) ||
			math.Abs(got[i]-want[i]) > 2e-14*math.Abs(want[i]) {
			// Allow floating-point differences in logarithmically generated grids.
			t.Errorf("ScaleFactors(%q)[%d] = %.17g, want %.17g",
				dir, i, got[i], want[i])
			break
		}
	}
}

func TestScaleFactors(t *testing.T) {
	base := t.TempDir()
	for _, tc := range readUtilReference(t).Scales {
		dir := filepath.Join(base, tc.Suite, "HaloExample")
		if tc.Error != "" {
			t.Run(tc.Suite, func(t *testing.T) {
				wantUtilPanic(t, func() { ScaleFactors(dir) })
			})
		} else {
			utilCase(t, tc.Suite, func(t *testing.T) { checkScales(t, dir, tc.Values) })
		}
	}
	t.Run("unknown suite", func(t *testing.T) {
		wantUtilPanic(t, func() { ScaleFactors("UnknownSuite/Halo") })
	})
}

func writeScaleFile(t *testing.T, dir string, values []float64) {
	t.Helper()
	path := filepath.Join(dir, "halos", "snap_scale.dat")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		// The synthetic schedule lives only in the test's temporary directory.
		t.Fatalf("Create scale-factor fixture directory: %v", err)
	}
	data := make([]byte, 8+8*len(values))
	binary.LittleEndian.PutUint64(data, uint64(len(values)))
	for i, value := range values {
		binary.LittleEndian.PutUint64(data[8+8*i:], math.Float64bits(value))
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		// Failure to write the input is distinct from failure to decode it.
		t.Fatalf("Write scale-factor fixture %q: %v", path, err)
	}
}

func TestScaleFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "MWest", "Halo004")
	// Overwriting the same file checks precedence and the no-caching contract.
	for _, want := range [][]float64{{0.1, 0.3, 1}, {0.2, 1}} {
		writeScaleFile(t, dir, want)
		utilCase(t, fmt.Sprint(want), func(t *testing.T) { checkScales(t, dir, want) })
		utilCase(t, "n_snap/"+fmt.Sprint(want), func(t *testing.T) {
			var got int
			Param(dir, "n_snap", &got)
			if got != len(want) {
				// n_snap must follow the on-disk schedule, not the suite fallback.
				t.Errorf("Param(%q, n_snap) = %d, want %d", dir, got, len(want))
			}
		})
	}
}

func TestRealScaleFactors(t *testing.T) {
	dir := os.Getenv("SYMLIB_DATA_DIR")
	if dir == "" {
		t.Skip("Set SYMLIB_DATA_DIR to the reference MWest/Halo004 directory")
	}
	ref := readUtilReference(t).RealHalo
	path := filepath.Join(dir, "halos", "snap_scale.dat")
	data, err := os.ReadFile(path)
	if err != nil {
		// An explicitly configured but unavailable dataset must fail.
		t.Fatalf("Read real scale-factor input %q: %v", path, err)
	}
	if got, want := fmt.Sprintf("%x", sha256.Sum256(data)), ref.ScaleSHA256; got != want {
		// Prevent stale reference data from masquerading as a reader failure.
		t.Fatalf("Scale-factor input %q SHA256 = %s, want %s", path, got, want)
	}
	utilCase(t, "Python schedule", func(t *testing.T) { checkScales(t, dir, ref.Scales) })
	utilCase(t, "n_snap", func(t *testing.T) {
		var got int
		Param(dir, "n_snap", &got)
		if want := len(ref.Scales); got != want {
			// The real halo has a non-default snapshot count.
			t.Errorf("Param(%q, n_snap) = %d, want %d", dir, got, want)
		}
	})
}

// AI-GENERATED-END
