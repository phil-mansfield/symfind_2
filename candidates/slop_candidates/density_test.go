package candidates

// AI-GENERATED-BEGIN: v=1; task="test density kernels and peak walks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"slices"
	"testing"

	"github.com/phil-mansfield/gravitree"
)

func TestM4Kernel(t *testing.T) {
	t.Run("float32", func(t *testing.T) { testM4Kernel[float32](t) })
	t.Run("float64", func(t *testing.T) { testM4Kernel[float64](t) })
}

func testM4Kernel[F Float](t *testing.T) {
	for _, tc := range []struct {
		q, want F
	}{
		{0, 1},
		{0.25, 23.0 / 32},
		{0.5, 0.25},
		{0.75, 1.0 / 32},
		{1, 0},
		{2, 0},
	} {
		got := M4Kernel(tc.q)
		// These binary fractions are exact for both floating-point types.
		if got != tc.want {
			t.Errorf("M4Kernel(%g): got %g, want %g", tc.q, got, tc.want)
		}
	}
}

func TestM4Density(t *testing.T) {
	t.Run("float32", func(t *testing.T) { testM4Density[float32](t, 2e-6) })
	t.Run("float64", func(t *testing.T) { testM4Density[float64](t, 1e-12) })
}

func testM4Density[F Float](t *testing.T, tol float64) {
	for _, tc := range []struct {
		name string
		r    []F
		want float64
	}{
		{name: "support boundary", r: []F{2}, want: 0},
		{name: "unit radius", r: []F{0, 0.5, 1}, want: 10 / math.Pi},
		{name: "double radius", r: []F{0, 1, 2}, want: 1.25 / math.Pi},
		{name: "half radius", r: []F{0, 0.25, 0.5}, want: 80 / math.Pi},
		{name: "no central particle", r: []F{1, 2}, want: 0.25 / math.Pi},
		{name: "repeated radius", r: []F{1, 1, 2}, want: 0.5 / math.Pi},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := float64(M4Density(tc.r, 3))
			// Unit-mass 3D densities must include the inverse h cubed.
			if math.IsNaN(got) || math.Abs(got-tc.want) > tol*math.Abs(tc.want) {
				t.Errorf("M4Density(%v, 3): got %g, want %g", tc.r, got, tc.want)
			}
		})
	}
}

func TestDensityKNN(t *testing.T) {
	x := [][3]float64{{0, 0, 0}, {1, 0, 0}, {3, 0, 0}}
	// Other-neighbor distances are (1,3), (1,2), and (2,3); self adds W(0).
	want := []float64{112 / (243 * math.Pi), 5 / (4 * math.Pi), 232 / (729 * math.Pi)}
	for _, tc := range []struct {
		name string
		x    [][3]float64
		k    int
		buf  [][]float64
		want []float64
	}{
		{name: "empty queries", k: 2, want: []float64{}},
		{name: "one neighbor", x: x, k: 1, want: []float64{8 / math.Pi, 8 / math.Pi, 1 / math.Pi}},
		{name: "two neighbors", x: x, k: 2, want: want},
		{name: "clamp neighbors", x: x, k: 16, want: want},
		{name: "nil buffer", x: x, k: 2, buf: [][]float64{nil}, want: want},
		{name: "grow buffer", x: x, k: 2, buf: [][]float64{{99}}, want: want},
		{name: "reuse capacity", x: x, k: 2, buf: [][]float64{make([]float64, 0, 3)}, want: want},
		{name: "shrink buffer", x: x, k: 2, buf: [][]float64{{99, 99, 99, 99}}, want: want},
		{name: "ignore extra buffer", x: x, k: 2, buf: [][]float64{nil, {99}}, want: want},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				// Valid input must return densities rather than panic.
				if got := recover(); got != nil {
					t.Errorf("DensityKNN_M4(%v, k=%d): got panic %v, want %v", tc.x, tc.k, got, tc.want)
				}
			}()
			tree := gravitree.NewTree(x, gravitree.TreeOptions{LeafSize: 1})
			got := DensityKNN_M4(tree, tc.x, tc.k, tc.buf...)
			// The output must have one entry per query particle.
			if len(got) != len(tc.want) {
				t.Fatalf("DensityKNN_M4(%v, k=%d): got length %d, want %d", tc.x, tc.k, len(got), len(tc.want))
			}
			for i := range got {
				// Compare with independently evaluated kernel values.
				if math.IsNaN(got[i]) || math.Abs(got[i]-tc.want[i]) > 1e-12*math.Abs(tc.want[i]) {
					t.Errorf("DensityKNN_M4(%v, k=%d), particle %d: got %g, want %g", tc.x, tc.k, i, got[i], tc.want[i])
				}
			}
			// Match the project's slices.Grow(buf, n) buffer convention.
			if len(got) > 0 && len(tc.buf) > 0 &&
				cap(tc.buf[0])-len(tc.buf[0]) >= len(got) &&
				&got[0] != &tc.buf[0][:cap(tc.buf[0])][0] {
				t.Errorf("DensityKNN_M4 buffer reuse: got new storage, want first buffer")
			}
			// Optional buffers after the first must be ignored.
			if len(tc.buf) > 1 && !slices.Equal(tc.buf[1], []float64{99}) {
				t.Errorf("DensityKNN_M4 extra buffer: got %v, want [99]", tc.buf[1])
			}
		})
	}
}

func TestFindPeaks(t *testing.T) {
	x := [][3]float64{{0, 0, 0}, {1, 0, 0}, {2.2, 0, 0}, {3.6, 0, 0}, {5.2, 0, 0}}
	rho := []float64{1, 2, 3, 4, 5}
	for _, tc := range []struct {
		name string
		x    [][3]float64
		rho  []float64
		x0   [][3]float64
		k    int
		buf  [][]int
		want []int
	}{
		{name: "empty seeds", x: x, rho: rho, k: 2, want: []int{}},
		{name: "multiple steps", x: x, rho: rho, x0: x[:1], k: 2, want: []int{4}},
		{name: "reordered subset", x: x, rho: rho, x0: [][3]float64{x[3], x[0], x[4]}, k: 2, want: []int{4, 4, 4}},
		{name: "exclude current particle", x: x, rho: rho, x0: x[:1], k: 1, want: []int{1}},
		{name: "outside particle zero", x: x, rho: []float64{100, 1, 2, 3, 4}, x0: x[4:], k: 1, want: []int{4}},
		{name: "equal density stays", x: x, rho: []float64{1, 2, 3, 4, 4}, x0: x[4:], k: 1, want: []int{4}},
		{name: "separate peaks", x: x, rho: []float64{1, 5, 2, 4, 3}, x0: x, k: 1, want: []int{1, 1, 1, 3, 3}},
		{name: "off particle seed", x: x, rho: rho, x0: [][3]float64{{0.1, 0, 0}}, k: 2, want: []int{4}},
		{name: "nil buffer", x: x, rho: rho, x0: x[:1], k: 2, buf: [][]int{nil}, want: []int{4}},
		{name: "grow buffer", x: x, rho: rho, x0: x, k: 2, buf: [][]int{{99}}, want: []int{4, 4, 4, 4, 4}},
		{name: "reuse capacity", x: x, rho: rho, x0: x[:1], k: 2, buf: [][]int{make([]int, 0, 1)}, want: []int{4}},
		{name: "shrink buffer", x: x, rho: rho, x0: x[:1], k: 2, buf: [][]int{{99, 99}}, want: []int{4}},
		{name: "ignore extra buffer", x: x, rho: rho, x0: x[:1], k: 2, buf: [][]int{nil, {99}}, want: []int{4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := gravitree.NewTree(tc.x, gravitree.TreeOptions{LeafSize: 1})
			got := FindPeaks(tree, tc.x, tc.rho, tc.x0, tc.k, tc.buf...)
			// Peak indices must follow strict ascent in original tree indexing.
			if !slices.Equal(got, tc.want) {
				t.Errorf("FindPeaks(x=%v, rho=%v, x0=%v, k=%d): got %v, want %v", tc.x, tc.rho, tc.x0, tc.k, got, tc.want)
			}
			// Match the project's slices.Grow(buf, n) buffer convention.
			if len(got) > 0 && len(tc.buf) > 0 &&
				cap(tc.buf[0])-len(tc.buf[0]) >= len(got) &&
				&got[0] != &tc.buf[0][:cap(tc.buf[0])][0] {
				t.Errorf("FindPeaks buffer reuse: got new storage, want first buffer")
			}
			// Optional buffers after the first must be ignored.
			if len(tc.buf) > 1 && !slices.Equal(tc.buf[1], []int{99}) {
				t.Errorf("FindPeaks extra buffer: got %v, want [99]", tc.buf[1])
			}
		})
	}
}

// AI-GENERATED-END
