package symlib

// AI-GENERATED-BEGIN: v=1; task="test symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func checkIO(t *testing.T, label string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		// Report the behavior and both values for a structural mismatch.
		t.Errorf("%s: got %v, want %v", label, got, want)
	}
}

func checkFloat(t *testing.T, label string, got float64, want *float64,
	tolerance float64) {
	t.Helper()
	if want == nil {
		if !math.IsNaN(got) {
			// Null reference values encode the documented NaN sentinel.
			t.Errorf("%s: got %g, want NaN", label, got)
		}
	} else if math.IsNaN(got) || math.IsInf(got, 0) ||
		math.Abs(got-*want) > tolerance {
		// Numeric mismatches include the actual tolerance in the diagnostic.
		t.Errorf("%s: got %.17g, want %.17g within %g",
			label, got, *want, tolerance)
	}
}

func putFixture(t *testing.T, path string, values ...any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		// Fixture setup must finish before reader behavior can be tested.
		t.Fatalf("Create fixture directory for %s: %v", path, err)
	}
	f, err := os.Create(path)
	if err != nil {
		// A fixture open failure is independent of decoding failures.
		t.Fatalf("Create fixture %s: %v", path, err)
	}
	defer f.Close()
	for _, value := range values {
		if err := binary.Write(f, binary.LittleEndian, value); err != nil {
			// Reject incomplete fixture files.
			t.Fatalf("Write fixture %s: %v", path, err)
		}
	}
}

// Two retained haloes share particles with each other and with a filtered
// false selection. Files have three snapshots and padded infall-core slots.
func ioFixture(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "MWest", "Halo004")
	writeScaleFile(t, dir, []float64{0.5, 0.75, 1})
	path := func(name string) string { return filepath.Join(dir, name) }
	pos := [][3]float32{
		{10, 20, 30}, {10, 20, 30}, {10, 20, 30},
		{10.01, 20, 30}, {10.01, 20, 30}, {10.01, 20, 30},
		{10.02, 20, 30}, {10.02, 20, 30}, {10.02, 20, 30},
	}
	vel := make([][3]float32, 9)
	for i := range vel {
		vel[i] = [3]float32{100, 200, 300}
	}
	putFixture(t, path("halos/subhalos.dat"), int32(3), int32(3),
		[]int32{0, 1, 2},
		[]float32{1e12, 1e12, 1e12, 1e10, 1e10, 1e10, 1e7, 1e7, 1e7},
		[]float32{200, 200, 200, 30, 30, 30, 2, 2, 2},
		make([]float32, 9), make([]int32, 9), pos, vel)
	putFixture(t, path("halos/tree_header.dat"), int32(3), int32(0),
		[]int32{0, 3, 6, 9}, []uint8{1, 1, 1}, []uint8{0, 0, 0},
		[]uint8{0, 1, 1}, []int32{-1, -1, -1}, []int32{-1, 1, 1})
	putFixture(t, path("halos/infall_cores.dat"), int64(3), int64(3),
		[]int32{-1, -1, -1, 0, 1, -1, 0, -1, -1})
	putFixture(t, path("particles/particle_header.dat"),
		[]int32{1, 3, 5, 5, 0, 0, 0, 2, 4, 1, 0, 0, 0, 2, 2, 1})
	putFixture(t, path("particles/tags.0.dat"),
		[]int32{1, 2}, []int16{0, 1}, []uint8{0, 0},
		[]int32{3, 4, 1, 5}, []int16{1, 2, 2, 2}, []uint8{0, 0, 1, 1},
		[]int32{5}, []int16{0}, []uint8{0})
	putFixture(t, path("particles/tags.lookup_table.dat"), int32(5),
		[]int16{0, 0, 1, 1, 2}, []int32{0, 1, 0, 1, 0})
	for snap := range 3 {
		for _, field := range []string{"x", "v"} {
			name := path(fmt.Sprintf("particles/snap_%03d/%s.0.dat", snap, field))
			values := []any{int32(0)}
			for owner, accretions := range [][]int{{0, 1}, {1, 2}, {0}} {
				n := 0
				for _, accretion := range accretions {
					if accretion <= snap {
						n++
					}
				}
				if n == 0 {
					continue
				}
				lo := [3]float32{10 + float32(owner), 20, 30}
				hi := [3]float32{lo[0] + 1, 22, 33}
				q := make([]uint16, 3*n)
				if n > 1 {
					q[3], q[4], q[5] = 65535, 65535, 65535
				}
				values = append(values, int64(n), lo, hi, q)
			}
			putFixture(t, name, values...)
		}
	}
	putFixture(t, path("particles/snap_001/E.dat"), []float32{11, 12, 21})
	return dir
}

func TestPartFlags(t *testing.T) {
	for _, id := range []uint64{0, 1, 1<<32 - 1, 1 << 32, 1<<62 - 1} {
		for _, ok := range []bool{false, true} {
			for _, smooth := range []bool{false, true} {
				p := Part{Flags1: ^uint32(0), Flags2: ^uint32(0)}
				p.SetID(id)
				p.SetOk(ok)
				p.SetSmooth(smooth)
				checkIO(t, "packed ID", p.ID(), id)
				checkIO(t, "packed Ok", p.Ok(), ok)
				checkIO(t, "packed Smooth", p.Smooth(), smooth)
				p.SetID(0)
				checkIO(t, "replace ID", p.ID(), uint64(0))
				checkIO(t, "SetID preserves Ok", p.Ok(), ok)
				checkIO(t, "SetID preserves Smooth", p.Smooth(), smooth)
			}
		}
	}
}

func TestParticles(t *testing.T) {
	part := NewParticles(ioFixture(t))
	for _, tc := range []struct {
		mode string
		want []int
	}{
		{"all", []int{2, 4}},
		{"current", []int{2, 1}},
		{"smooth", []int{2, 2}},
		{"stars", []int{2, 2}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			rows := part.Read(1, -1, tc.mode)
			checkIO(t, "selected catalogue length", len(rows), 2)
			checkIO(t, "Count", part.Count(1, -1, tc.mode), tc.want)
			for i, row := range rows {
				checkIO(t, fmt.Sprintf("Read halo %d length", i), len(row), tc.want[i])
			}
			checkIO(t, "halo 0 first energy", rows[0][0].E, float32(11))
			checkIO(t, "halo 1 first energy", rows[1][0].E, float32(21))
			cores := part.CoreIndices(1, -1, tc.mode)
			checkIO(t, "host has no cores", cores[0], []int(nil))
			want := []int{0, 1, -1}
			if tc.mode == "current" {
				want = []int{0, -1, -1}
			}
			checkIO(t, "padded core indices", cores[1], want)
		})
	}
	rows := part.Read(2, -1, "all")
	checkIO(t, "transferred IDs", []uint64{rows[1][2].ID(), rows[1][3].ID()},
		[]uint64{1, 5})
	checkIO(t, "transferred particle is not smooth", rows[1][2].Smooth(), false)
	checkIO(t, "shared owner position", rows[1][2].X, rows[0][0].X)
	checkIO(t, "missing energy", math.IsNaN(float64(rows[1][0].E)), true)
	checkIO(t, "single halo counts", part.Count(1, 1, "all"), []int{-1, 4})
	checkIO(t, "all count ignores snapshot", part.Count(-1, -1, "all"), []int{2, 4})
	checkIO(t, "smooth cores ignore snapshot", part.CoreIndices(-1, 1, "smooth")[1],
		[]int{0, 1, -1})
	checkIO(t, "empty selected halo is non-nil", part.Read(0, 1, "current")[1] != nil, true)
}

func TestParticleBuffers(t *testing.T) {
	part := NewParticles(ioFixture(t))
	rows := part.Read(2, -1, "all")
	start := &rows[0][0]
	checkIO(t, "contiguous particle storage", &rows[0][:cap(rows[0])][2], &rows[1][0])
	rows = part.Read(1, 1, "current", rows)
	checkIO(t, "reuse particle storage", &rows[1][0], start)
	checkIO(t, "clear unselected halo", rows[0], []Part(nil))
	rows = part.Read(0, 1, "current", rows)
	checkIO(t, "empty reused selection", len(rows[1]), 0)
	rows = part.Read(2, 0, "all", rows)
	checkIO(t, "empty buffer retains capacity", &rows[0][0], start)
	checkIO(t, "clear previously selected halo", rows[1], []Part(nil))
	before := append([]Part(nil), rows[0]...)
	part.Read(2, -1, "all")
	// Compare fields without NaN energy, which is unequal to itself.
	checkIO(t, "fresh read preserves earlier positions", rows[0][0].X, before[0].X)
	checkIO(t, "fresh read preserves earlier flags", rows[0][0].Flags1, before[0].Flags1)
	counts := []int{99, 99}
	checkIO(t, "overwrite count buffer", part.Count(1, 0, "current", counts), []int{2, -1})
	cores := part.CoreIndices(1, 1, "all")
	cores = part.CoreIndices(1, 0, "all", cores)
	checkIO(t, "clear core buffer", cores, [][]int{nil, nil})
}

func TestAccuracy(t *testing.T) {
	part := NewParticles(ioFixture(t))
	for _, tc := range []struct {
		mode   string
		factor float64
	}{
		{"x", 0.75 * 1000 / 0.7},
		{"v", math.Sqrt(0.75)},
	} {
		got := part.Accuracy(1, 1, tc.mode)
		for d := range 3 {
			want := float64(d+1) / 65535 * tc.factor
			checkFloat(t, tc.mode+" quantization", float64(got[1][d]), &want, want*1e-6)
			checkIO(t, "unselected accuracy is NaN", math.IsNaN(float64(got[0][d])), true)
		}
	}
	checkIO(t, "empty smooth block accuracy", math.IsNaN(float64(part.Accuracy(0, 1, "x")[1][0])), true)
}

func TestParticleErrors(t *testing.T) {
	part := NewParticles(ioFixture(t))
	for _, tc := range []struct {
		name string
		fn   func()
	}{
		{"negative snapshot", func() { part.Read(-1, -1, "all") }},
		{"large snapshot", func() { part.Read(3, -1, "all") }},
		{"invalid halo", func() { part.Count(1, 2, "all") }},
		{"invalid mode", func() { part.Read(1, -1, "bad") }},
		{"current cores need snapshot", func() { part.CoreIndices(-1, -1, "current") }},
		{"invalid accuracy mode", func() { part.Accuracy(1, -1, "bad") }},
	} {
		t.Run(tc.name, func(t *testing.T) { wantUtilPanic(t, tc.fn) })
	}
}

func TestParticleConcurrent(t *testing.T) {
	part := NewParticles(ioFixture(t))
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 3 {
				rows := part.Read(1, 1, "current")
				checkIO(t, "concurrent ID", rows[1][0].ID(), uint64(3))
				checkIO(t, "concurrent count", part.Count(1, 1, "current"), []int{-1, 1})
				part.CoreIndices(1, 1, "current")
				part.Accuracy(1, 1, "x")
			}
		})
	}
	wg.Wait()
}

func TestHaloCatalogues(t *testing.T) {
	dir := ioFixture(t)
	rows, history := ReadHaloes(dir, "RCT")
	checkIO(t, "filter false selections", len(rows), 2)
	checkIO(t, "matching histories", len(history), 2)
	checkIO(t, "absent Symfind radius", math.IsNaN(rows[1][1].R50), true)
	checkIO(t, "absent Symfind flags", rows[1][1].Flags, uint64(0))
	checkIO(t, "host relative position", rows[0][0].X, [3]float64{})
	checkIO(t, "host relative velocity", rows[0][0].V, [3]float64{})
	checkIO(t, "tree branch bounds", []int{history[1].BranchIndex,
		history[1].Start, history[1].End}, []int{1, 3, 6})
	path := filepath.Join(dir, "halos", "cores_fid3.dat")
	putFixture(t, path, int64(3), int64(3),
		make([][3]float32, 9), make([][3]float32, 9),
		make([]float32, 9), []float32{0, 0, 0, 0, 5, 6, 0, 0, 0},
		[]float32{0, 0, 0, 0, 7, 8, 0, 0, 0}, make([]float32, 9),
		make([]float32, 9), []float32{0, 0, 0, 0, 100, 200, 0, 0, 0},
		make([]float32, 36), []uint8{0, 0, 0, 0, 1, 1, 0, 0, 0},
		make([]uint8, 9), []uint8{0, 0, 0, 0, 1, 0, 0, 0, 0},
		[]uint8{0, 0, 0, 0, 1, 0, 0, 0, 0},
		[]uint8{0, 0, 0, 0, 1, 0, 0, 0, 0})
	rows, _ = ReadHaloes(dir, "Symfind-1")
	checkIO(t, "fid3 fallback mass", rows[1][1].M, float64(100))
	checkIO(t, "Symfind flags", rows[1][1].Flags, HaloFlagInterp|HaloFlagIsErr)
	checkIO(t, "invalid Symfind flags cleared", rows[1][0].Flags, uint64(0))
	checkIO(t, "invalid Symfind mass", math.IsNaN(rows[1][0].M), true)
	rows, _ = ReadHaloes(dir, "RCT")
	checkIO(t, "Rockstar error flag", rows[1][1].Flags, HaloFlagIsErr)
	checkIO(t, "Rockstar erroneous radius", math.IsNaN(rows[1][1].R50), true)
	checkIO(t, "Rockstar measured radius", rows[1][2].R50, float64(8))
	// A present fid4 file takes precedence, including when it is malformed.
	putFixture(t, filepath.Join(dir, "halos", "cores_fid4.dat"), int64(999))
	wantUtilPanic(t, func() { ReadHaloes(dir, "Symfind-1") })
}

func TestMalformedIO(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		values     []any
		run        func(string)
	}{
		{"truncated catalogue", "halos/subhalos.dat", []any{int32(3), int32(3)},
			func(dir string) { ReadHaloes(dir, "RCT") }},
		{"truncated tag file", "particles/tags.0.dat", []any{int32(1)},
			func(dir string) { NewParticles(dir) }},
		{"wrong vector code", "particles/snap_001/x.0.dat", []any{int32(1)},
			func(dir string) { NewParticles(dir).Read(1, 0, "smooth") }},
		{"wrong vector count", "particles/snap_001/x.0.dat", []any{int32(0), int64(99)},
			func(dir string) { NewParticles(dir).Read(1, 0, "smooth") }},
		{"wrong energy length", "particles/snap_001/E.dat", []any{float32(1)},
			func(dir string) { NewParticles(dir).Read(1, 0, "smooth") }},
		{"wrong core dimensions", "halos/infall_cores.dat", []any{int64(99), int64(3)},
			func(dir string) { NewParticles(dir).CoreIndices(1, -1, "all") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := ioFixture(t)
			putFixture(t, filepath.Join(dir, tc.path), tc.values...)
			wantUtilPanic(t, func() { tc.run(dir) })
		})
	}
	t.Run("unknown finder", func(t *testing.T) {
		wantUtilPanic(t, func() { ReadHaloes(ioFixture(t), "unknown") })
	})
	t.Run("missing Symfind catalogue", func(t *testing.T) {
		wantUtilPanic(t, func() { ReadHaloes(ioFixture(t), "Symfind-1") })
	})
}

type ioReference struct {
	Inputs     map[string]string
	Catalogues []struct {
		Finder string
		Haloes [][]struct {
			X, V   [3]*float64
			M, R50 *float64
			Flags  uint64
			Ok     bool
		}
	}
	Histories []struct {
		Mpeak, Vpeak    float64
		MpeakPre        float64 `json:"mpeak_pre"`
		DisruptSnap     int     `json:"disrupt_snap"`
		InfallSnap      int     `json:"infall_snap"`
		HostInfallSnap  int     `json:"host_infall_snap"`
		HostInfallRatio float64 `json:"host_infall_ratio"`
		BranchIndex     int     `json:"branch_index"`
		Start, End      int
		Flags           uint64
	}
	Particles []struct {
		Snap, Halo, Count int
		Cores             []int
		Mode              string
		DX, DV            [3]*float64
		Entries           []struct {
			Index        int
			ID           uint64
			X, V, DX, DV [3]*float64
			E            *float64
			EInf         int `json:"e_inf"`
			Ok, Smooth   bool
		}
	}
}

func TestRealIO(t *testing.T) {
	dir := os.Getenv("SYMLIB_DATA_DIR")
	if dir == "" {
		t.Skip("Set SYMLIB_DATA_DIR to the reference MWest/Halo004 directory")
	}
	f, err := os.Open("testdata/io_reference.json.gz")
	if err != nil {
		// Configured real-data comparisons require their frozen expectations.
		t.Fatalf("Open frozen I/O reference: %v", err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		// A malformed compressed fixture is a setup failure.
		t.Fatalf("Open gzip I/O reference: %v", err)
	}
	defer z.Close()
	var ref ioReference
	if err := json.NewDecoder(z).Decode(&ref); err != nil {
		// Reject incomplete expectations before exercising readers.
		t.Fatalf("Decode frozen I/O reference: %v", err)
	}
	for name, want := range ref.Inputs {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			// An explicitly configured dataset must exist in full.
			t.Fatalf("Read real input %s: %v", name, err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != want {
			// Stop before comparing stale expectations to a different dataset.
			t.Fatalf("Real input %s SHA256 = %s, want %s", name, got, want)
		}
	}
	for _, tc := range ref.Catalogues {
		t.Run(tc.Finder, func(t *testing.T) {
			got, history := ReadHaloes(dir, tc.Finder)
			checkIO(t, "catalogue length", len(got), len(tc.Haloes))
			checkIO(t, "history length", len(history), len(ref.Histories))
			if len(got) != len(tc.Haloes) || len(history) != len(ref.Histories) {
				return
			}
			for i, row := range tc.Haloes {
				checkIO(t, "catalogue snapshot count", len(got[i]), len(row))
				for snap, want := range row {
					h := got[i][snap]
					label := fmt.Sprintf("%s halo=%d snap=%d", tc.Finder, i, snap)
					checkIO(t, label+" Ok", h.Ok, want.Ok)
					checkIO(t, label+" Flags", h.Flags, want.Flags)
					checkFloat(t, label+" M", h.M, want.M, relative(want.M, 3e-6))
					checkFloat(t, label+" R50", h.R50, want.R50, relative(want.R50, 3e-6))
					for d := range 3 {
						checkFloat(t, fmt.Sprintf("%s X[%d]", label, d), h.X[d], want.X[d], relative(want.X[d], 3e-6))
						checkFloat(t, fmt.Sprintf("%s V[%d]", label, d), h.V[d], want.V[d], relative(want.V[d], 3e-6))
					}
				}
			}
			for i, want := range ref.Histories {
				got := history[i]
				label := fmt.Sprintf("history halo=%d", i)
				checkFloat(t, label+" Mpeak", got.Mpeak, &want.Mpeak, math.Abs(want.Mpeak)*3e-6)
				checkFloat(t, label+" MpeakPre", got.MpeakPre, &want.MpeakPre, math.Abs(want.MpeakPre)*3e-6)
				checkFloat(t, label+" Vpeak", got.Vpeak, &want.Vpeak, math.Abs(want.Vpeak)*3e-6)
				checkFloat(t, label+" ratio", got.HostInfallRatio, &want.HostInfallRatio, math.Abs(want.HostInfallRatio)*3e-6)
				checkIO(t, label+" integers", []int{got.DisruptSnap, got.InfallSnap,
					got.HostInfallSnap, got.BranchIndex, got.Start, got.End},
					[]int{want.DisruptSnap, want.InfallSnap, want.HostInfallSnap,
						want.BranchIndex, want.Start, want.End})
				checkIO(t, label+" Flags", got.Flags, want.Flags)
			}
		})
	}
	part := NewParticles(dir)
	for _, tc := range ref.Particles {
		name := fmt.Sprintf("snap=%d/halo=%d/%s", tc.Snap, tc.Halo, tc.Mode)
		t.Run(name, func(t *testing.T) {
			rows := part.Read(tc.Snap, tc.Halo, tc.Mode)
			row := rows[tc.Halo]
			checkIO(t, name+" count", len(row), tc.Count)
			checkIO(t, name+" Count method", part.Count(tc.Snap, tc.Halo, tc.Mode)[tc.Halo], tc.Count)
			checkIO(t, name+" CoreIndices", part.CoreIndices(tc.Snap, tc.Halo, tc.Mode)[tc.Halo], tc.Cores)
			if len(row) != tc.Count {
				return
			}
			for _, want := range tc.Entries {
				got := row[want.Index]
				label := fmt.Sprintf("%s index=%d id=%d", name, want.Index, want.ID)
				checkIO(t, label+" ID", got.ID(), want.ID)
				checkIO(t, label+" Ok", got.Ok(), want.Ok)
				checkIO(t, label+" Smooth", got.Smooth(), want.Smooth)
				if want.EInf != 0 {
					checkIO(t, label+" infinite E", math.IsInf(float64(got.E), want.EInf), true)
				} else {
					checkFloat(t, label+" E", float64(got.E), want.E, 0)
				}
				for d := range 3 {
					// Independent source widths plus float32 rounding allowance.
					checkFloat(t, fmt.Sprintf("%s X[%d]", label, d), float64(got.X[d]), want.X[d],
						quantTolerance(want.X[d], want.DX[d]))
					checkFloat(t, fmt.Sprintf("%s V[%d]", label, d), float64(got.V[d]), want.V[d],
						quantTolerance(want.V[d], want.DV[d]))
				}
			}
			for _, field := range []string{"x", "v"} {
				got := part.Accuracy(tc.Snap, tc.Halo, field)[tc.Halo]
				want := tc.DX
				if field == "v" {
					want = tc.DV
				}
				for d := range 3 {
					checkFloat(t, name+" accuracy "+field, float64(got[d]), want[d], relative(want[d], 1e-6))
				}
			}
		})
	}
}

func relative(value *float64, fraction float64) float64 {
	if value == nil {
		return 0
	}
	return max(1e-6, math.Abs(*value)*fraction)
}

func quantTolerance(value, width *float64) float64 {
	if value == nil || width == nil {
		return 0
	}
	return *width + max(1e-5, math.Abs(*value)*3e-7)
}

// AI-GENERATED-END
