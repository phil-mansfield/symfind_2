// AI-GENERATED-BEGIN: v=1; task="test energy distribution export"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
package main

import (
	"math"
	"path/filepath"
	"slices"
	"testing"

	"github.com/phil-mansfield/chimera/hdf5"
	"github.com/phil-mansfield/gravitree"
	candidates "github.com/phil-mansfield/symfind_2/candidates/non_slop_candidates"
	"github.com/phil-mansfield/symfind_2/candidates/non_slop_candidates/symlib"
)

func TestSelection(t *testing.T) {
	for _, tc := range []struct {
		arg  string
		want []int
	}{
		{arg: "-1", want: []int{1, 2, 3}},
		{arg: "2", want: []int{2}},
		{arg: "3,1,3", want: []int{3, 1}},
		{arg: "0"}, {arg: "4"}, {arg: "-1,2"}, {arg: ""},
	} {
		got, err := subhaloes(tc.arg, 4)
		// Invalid selections must fail instead of silently changing scope.
		if (err != nil) != (tc.want == nil) || !slices.Equal(got, tc.want) {
			t.Errorf("subhaloes(%q, 4): got %v, error %v; want %v",
				tc.arg, got, err, tc.want)
		}
	}
}

func TestSnapshots(t *testing.T) {
	for _, tc := range []struct {
		name   string
		ok     []bool
		infall int
		want   [3]int
		bad    bool
	}{
		{name: "midpoint down", ok: []bool{true, true, true, true, false}, want: [3]int{0, 1, 3}},
		{name: "coincident", ok: []bool{false, true, false}, infall: 1, want: [3]int{1, 1, 1}},
		{name: "missing infall", ok: []bool{false, true}, bad: true},
		{name: "missing midpoint", ok: []bool{true, false, true}, bad: true},
		{name: "no valid snapshot", ok: []bool{false, false}, bad: true},
		{name: "no infall", ok: []bool{true}, infall: -1, bad: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := make([]symlib.Halo, len(tc.ok))
			for i := range row {
				row[i].Ok = tc.ok[i]
			}
			got, err := snapshots(row, tc.infall)
			// Missing centres must fail; valid selections preserve exact times.
			if (err != nil) != tc.bad || (!tc.bad && got != tc.want) {
				t.Errorf("snapshots(%v, %d): got %v, error %v; want %v, error %t",
					tc.ok, tc.infall, got, err, tc.want, tc.bad)
			}
		})
	}
}

func TestEvaluate(t *testing.T) {
	param := map[string]float64{"mp": 1 / candidates.GCosmo, "eps": 1, "a": 1}
	halo := symlib.Halo{X: [3]float64{3, 4, 5}, V: [3]float64{7, 8, 9}}
	x := [][3]float64{halo.X}
	v := [][3]float64{{7.5, 8.25, 9.125}}
	for _, tc := range []struct {
		name  string
		m     method
		want  float64
		bound bool
	}{
		{name: "spherical", want: -1, bound: true},
		{name: "spherical iterative", m: method{iter: true}, want: -1, bound: true},
		{name: "tree", m: method{opt: candidates.EnergyOptions{PotentialMethod: candidates.Tree}}, want: 0},
		{name: "tree iterative", m: method{iter: true, opt: candidates.EnergyOptions{PotentialMethod: candidates.Tree}}, want: math.Inf(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, bound := evaluate(param, x, v, halo, tc.m)
			// Potentials must exclude kinetic energy in the moving halo frame.
			if len(got) != 1 || got[0] != tc.want {
				t.Errorf("evaluate(%v, %v, %+v) potential: got %v, want [%g]",
					x, v, tc.m, got, tc.want)
			}
			// A lone tree particle is unbound because self pairs are excluded.
			if len(bound) != 1 || bound[0] != tc.bound {
				t.Errorf("evaluate(%v, %v, %+v) bound: got %v, want [%t]",
					x, v, tc.m, bound, tc.bound)
			}
		})
	}
}

func TestSnapshotHDF5(t *testing.T) {
	methods, err := parseMethods("tree,tree_iter,spherical,spherical_iter")
	// A valid method list must permit round-trip verification.
	if err != nil {
		t.Fatalf("parseMethods with four supported methods: %v", err)
	}
	// Tight opening permits exact direct-sum expectations in this fixture.
	for i := range methods {
		methods[i].opt.TreeOptions = &gravitree.TreeOptions{
			Criteria: gravitree.BarnesHut, Theta: 1e-10,
		}
	}
	row := make([]symlib.Part, 4)
	for i := range row {
		row[i].SetID(uint64(i + 10))
		row[i].SetOk(i < 3)
	}
	row[1].X[0] = 1
	row[2].X[0], row[2].V[0] = 100, 100
	path := filepath.Join(t.TempDir(), "energy.hdf5")
	f, err := hdf5.Open(path, "w+")
	// HDF5 creation is required to exercise the actual output interface.
	if err != nil {
		t.Fatalf("hdf5.Open(%q): %v", path, err)
	}
	defer f.Close()
	param := map[string]float64{"mp": 1 / candidates.GCosmo, "eps": 2, "a": 0.5}
	err = writeSnapshot(f, "/snapshot", 7, param, row, symlib.Halo{Ok: true}, methods)
	// Snapshot writing must succeed before closing and reopening the file.
	if err != nil {
		t.Fatalf("writeSnapshot with one removed and one invalid particle: %v", err)
	}
	// Closing flushes the actual HDF5 file before reading it independently.
	if err := f.Close(); err != nil {
		t.Fatalf("close written HDF5 file: %v", err)
	}
	f, err = hdf5.Open(path, "r")
	// Reopening verifies data persisted beyond the writer handle.
	if err != nil {
		t.Fatalf("reopen HDF5 file: %v", err)
	}
	defer f.Close()
	for _, tc := range []struct {
		name string
		want []float64
	}{
		{name: "r", want: []float64{0, 1, 100, math.NaN()}},
		{name: "v2", want: []float64{0, 0, 10000, math.NaN()}},
		{name: "fraction_tree_iter", want: []float64{2.0 / 3, 2.0 / 3}},
		{name: "fraction_spherical_iter", want: []float64{2.0 / 3, 2.0 / 3}},
		{name: "phi_tree_iter", want: []float64{-1 / math.Sqrt(2), -1 / math.Sqrt(2), math.Inf(1), math.NaN()}},
		{name: "phi_spherical_iter", want: []float64{-1 - 1/math.Sqrt(2), -2 / math.Sqrt(2), math.Inf(1), math.NaN()}},
	} {
		got := make([]float64, len(tc.want))
		// Stored datasets must be readable with their documented type.
		if err := f.Get("/snapshot/"+tc.name, got); err != nil {
			t.Fatalf("read dataset %s: %v", tc.name, err)
		}
		for i := range got {
			match := math.IsNaN(got[i]) && math.IsNaN(tc.want[i])
			match = match || got[i] == tc.want[i] || math.Abs(got[i]-tc.want[i]) < 1e-12
			// Fractions exclude invalid inputs and include the final iteration.
			// Particle arrays retain +Inf and NaN for removed and invalid entries.
			if !match {
				t.Errorf("dataset %s entry %d: got %g, want %g",
					tc.name, i, got[i], tc.want[i])
			}
		}
	}
	for _, name := range []string{"bound_tree_iter", "bound_spherical_iter"} {
		got, want := make([]uint8, 4), []uint8{1, 1, 0, 0}
		err := f.Get("/snapshot/"+name, got)
		// Converged masks distinguish removed and invalid entries from survivors.
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("dataset %s: got %v, error %v; want %v", name, got, err, want)
		}
	}
}

// AI-GENERATED-END
