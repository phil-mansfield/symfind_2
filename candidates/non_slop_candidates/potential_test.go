package candidates

// AI-GENERATED-BEGIN: v=1; task="test SphericalPotential"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
import (
	"math"
	"testing"
)

func TestSphericalPotential(t *testing.T) {
	t.Run("float32", func(t *testing.T) { testPotential[float32](t, 2e-6) })
	t.Run("float64", func(t *testing.T) { testPotential[float64](t, 1e-12) })
}

func testPotential[F Float](t *testing.T, tol float64) {
	const mp = 1e6
	const g = GCosmo * mp
	cases := []struct {
		name string
		x    [][3]F
		x0   [3]F
		eps  float64
		a    float64
		ok   [][]bool
		want []float64
	}{
		{name: "empty", eps: 1, a: 1, want: []float64{}},
		{name: "empty masked", eps: 1, a: 1, ok: [][]bool{{}}, want: []float64{}},
		{name: "all false", x: [][3]F{{1, 0, 0}, {2, 0, 0}, {3, 0, 0}}, eps: 1, a: 1, ok: [][]bool{{false, false, false}}, want: []float64{0, 0, 0}},
		{name: "central particle", x: [][3]F{{0, 0, 0}}, eps: 2, a: 0.5, want: []float64{-g}},
		{name: "off center", x: [][3]F{{3, 4, 0}}, eps: 12, a: 1, want: []float64{-g / 13}},
		{name: "two shells", x: [][3]F{{1, 0, 0}, {2, 0, 0}}, a: 1, want: []float64{-1.5 * g, -g}},
		{name: "softened shells", x: [][3]F{{0, 0, 0}, {3, 0, 0}}, eps: 4, a: 1, want: []float64{-g * (1.0/4 + 1.0/5), -2 * g / 5}},
		{name: "equal radii", x: [][3]F{{3, 4, 0}, {-5, 0, 0}, {0, 0, 5}}, eps: 12, a: 1, want: []float64{-3 * g / 13, -3 * g / 13, -3 * g / 13}},
		{name: "unsorted", x: [][3]F{{4, 0, 0}, {1, 0, 0}, {2, 0, 0}}, a: 1, want: []float64{-0.75 * g, -1.75 * g, -1.25 * g}},
		{name: "mixed mask", x: [][3]F{{4, 0, 0}, {1, 0, 0}, {2, 0, 0}, {3, 0, 0}}, a: 1, ok: [][]bool{{true, false, true, false}}, want: []float64{-0.5 * g, 0, -0.75 * g, 0}},
		{name: "all true", x: [][3]F{{4, 0, 0}, {1, 0, 0}, {2, 0, 0}}, a: 1, ok: [][]bool{{true, true, true}}, want: []float64{-0.75 * g, -1.75 * g, -1.25 * g}},
		{name: "translated center", x: [][3]F{{12, -4, 2}, {9, -4, 2}, {10, -4, 2}}, x0: [3]F{8, -4, 2}, a: 1, want: []float64{-0.75 * g, -1.75 * g, -1.25 * g}},
		{name: "scale factor", x: [][3]F{{3, 0, 0}}, eps: 8, a: 0.5, want: []float64{-g / 5}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			param := map[string]float64{"mp": mp, "eps": tc.eps, "a": tc.a}
			got := SphericalPotential(param, tc.x, tc.x0, tc.ok...)
			checkPotential(t, got, tc.want, tol)
		})
	}

	for _, tc := range []struct {
		name string
		ok   []bool
	}{
		{name: "short mask", ok: []bool{true}},
		{name: "long mask", ok: []bool{true, true, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				// A mask whose length differs from x must panic.
				if got := recover(); got == nil {
					t.Errorf("SphericalPotential with x length 2 and mask %v: want panic, got none", tc.ok)
				}
			}()
			param := map[string]float64{"mp": mp, "eps": 1, "a": 1}
			SphericalPotential(param, [][3]F{{1, 0, 0}, {2, 0, 0}}, [3]F{}, tc.ok)
		})
	}

	for _, tc := range []struct {
		name string
		ok   [][]bool
	}{
		{name: "direct sum"},
		{name: "masked direct sum", ok: [][]bool{{true, false, true, true, false, true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := [][3]F{
				{2, -1, 4}, {-3, 2, 1}, {1, 1, 1},
				{0, -2, 3}, {7, 1, -1}, {-1, 4, 2},
			}
			x0 := [3]F{1, -1, 2}
			param := map[string]float64{"mp": mp, "eps": 1.5, "a": 0.5}

			// Evaluate each shell independently, without sorting or a recurrence.
			radius := make([]float64, len(x))
			for i := range x {
				r2 := math.Pow(param["eps"]*param["a"], 2)
				for dim := range 3 {
					dx := float64(x[i][dim]) - float64(x0[dim])
					r2 += dx * dx
				}
				radius[i] = math.Sqrt(r2)
			}
			want := make([]float64, len(x))
			for i := range x {
				if len(tc.ok) > 0 && !tc.ok[0][i] {
					continue
				}
				for j := range x {
					if len(tc.ok) == 0 || tc.ok[0][j] {
						want[i] -= g / math.Max(radius[i], radius[j])
					}
				}
			}
			got := SphericalPotential(param, x, x0, tc.ok...)
			checkPotential(t, got, want, tol)
		})
	}
}

func checkPotential[F Float](t *testing.T, got []F, want []float64, tol float64) {
	t.Helper()

	// A length mismatch prevents comparison at the original particle indices.
	if len(got) != len(want) {
		t.Fatalf("SphericalPotential output: want length %d, got %d (%v)",
			len(want), len(got), got)
	}
	for i := range want {
		// Zero entries must be exact; other entries use relative tolerance.
		if math.IsNaN(float64(got[i])) ||
			math.Abs(float64(got[i])-want[i]) > tol*math.Abs(want[i]) {
			t.Errorf("SphericalPotential particle %d: want %.16g, got %.16g (relative tolerance %g)",
				i, want[i], got[i], tol)
		}
	}
}

// AI-GENERATED-END
