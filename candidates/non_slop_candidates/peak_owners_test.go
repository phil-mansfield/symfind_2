package candidates

// AI-GENERATED-BEGIN: v=1; task="test VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"slices"
	"testing"

	"github.com/phil-mansfield/gravitree"
)

func TestPeakOwners(t *testing.T) {
	for _, tc := range []struct {
		name   string
		x, rho []float64
		k      int
		want   []int
	}{
		{name: "empty", k: 16, want: []int{}},
		{name: "unassigned neighbors", x: []float64{0, 1, 2.2}, rho: []float64{3, 2, 1}, k: 1, want: []int{0, 0, 0}},
		{name: "separate basins", x: []float64{0, 1, 10, 11}, rho: []float64{4, 3, 2, 1}, k: 1, want: []int{0, 0, 2, 2}},
		{name: "saddle preserves labels", x: []float64{0, 10, 1, 9, 5, 11.5}, rho: []float64{10, 9, 8, 7, 6, 5}, k: 2, want: []int{0, 1, 0, 1, 0, 0}},
		{name: "equal density", x: []float64{0, 1, 2.2}, rho: []float64{2, 2, 2}, k: 1, want: []int{0, 0, 0}},
		{name: "clamp neighbors", x: []float64{0, 1, 2}, rho: []float64{1, 3, 2}, k: 16, want: []int{1, 1, 1}},
		{name: "zero neighbors", x: []float64{0, 1}, rho: []float64{1, 2}, k: 0, want: []int{0, 1}},
		{name: "coincident", x: []float64{0, 0, 0}, rho: []float64{math.Inf(1), math.Inf(1), math.Inf(1)}, k: 1, want: []int{0, 0, 0}},
		{name: "reordered", x: []float64{11, 1, 10, 0}, rho: []float64{1, 3, 2, 4}, k: 1, want: []int{2, 3, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := make([][3]float64, len(tc.x))
			for i := range x {
				x[i][0] = tc.x[i]
			}
			for _, leaf := range []int{1, 16} {
				// Gravitree cannot split a leaf of identical coordinates.
				if tc.name == "coincident" {
					leaf = len(x)
				}
				tree := gravitree.NewTree(x, gravitree.TreeOptions{LeafSize: leaf})
				buf := make([]int, 0, len(x))
				got := PeakOwners(tree, x, tc.rho, tc.k, buf)
				// Labels must match the hand-assigned basins for either tree layout.
				if !slices.Equal(got, tc.want) {
					t.Errorf("PeakOwners(x=%v, rho=%v, k=%d, leaf=%d): got %v, want %v", tc.x, tc.rho, tc.k, leaf, got, tc.want)
				}
				// A zero-length buffer with sufficient capacity must be reused.
				if len(got) > 0 && &got[0] != &buf[:cap(buf)][0] {
					t.Error("PeakOwners buffer: got new storage, want supplied storage")
				}
			}
		})
	}
}

func TestVotePeak(t *testing.T) {
	ids, owners := []int64{10, 20, 30, 40}, []int{0, 2, 2, 0}
	for _, tc := range []struct {
		name  string
		cores []int64
		want  int
	}{
		{name: "majority", cores: []int64{10, 20, 30}, want: 2},
		{name: "tie", cores: []int64{30, 10}, want: 0},
		{name: "missing voter", cores: []int64{10, 99}, want: -1},
		{name: "duplicate voter", cores: []int64{20, 20}, want: -1},
		{name: "no voters", want: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := VotePeak(ids, owners, tc.cores)
			// Every valid core votes once; missing or repeated voters fail.
			if got != tc.want {
				t.Errorf("VotePeak(cores=%v): got %d, want %d", tc.cores, got, tc.want)
			}
		})
	}
}

func TestSPHAverages(t *testing.T) {
	t.Run("float32", func(t *testing.T) { testSPHAverages[float32](t, 1e-6) })
	t.Run("float64", func(t *testing.T) { testSPHAverages[float64](t, 1e-12) })
}

func testSPHAverages[F Float](t *testing.T, tol float64) {
	for _, tc := range []struct {
		name      string
		r, values []F
		want      float64
	}{
		{name: "kernel weights", r: []F{0, 1, 2}, values: []F{2, 10, 1000}, want: 3.6},
		{name: "coincident", r: []F{0, 0}, values: []F{2, 4}, want: 3},
		{name: "singleton", r: []F{0}, values: []F{2}, want: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := float64(M4ScalarAverage(tc.r, tc.values, 3))
			// The farthest neighbor has zero weight; zero extent uses a mean.
			if math.IsNaN(got) || math.Abs(got-tc.want) > tol {
				t.Errorf("M4ScalarAverage(%v, %v): got %g, want %g", tc.r, tc.values, got, tc.want)
			}
			x := make([][3]F, len(tc.values))
			for i, v := range tc.values {
				x[i] = [3]F{v, 2 * v, -v}
			}
			gotVector := M4VectorAverage(tc.r, x, 3)
			for d, want := range []float64{tc.want, 2 * tc.want, -tc.want} {
				got := float64(gotVector[d])
				// Each vector component must use the same SPH weights.
				if math.IsNaN(got) || math.Abs(got-want) > tol {
					t.Errorf("M4VectorAverage(%v, %v) dimension %d: got %g, want %g", tc.r, x, d, got, want)
				}
			}
		})
	}
}

// AI-GENERATED-END
