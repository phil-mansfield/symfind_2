package candidates

// AI-GENERATED-BEGIN: v=1; task="test potential method selection"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"testing"

	"github.com/phil-mansfield/gravitree"
)

func TestEnergyPotential(t *testing.T) {
	t.Run("float32", func(t *testing.T) { testEnergyPotential[float32](t, 2e-6) })
	t.Run("float64", func(t *testing.T) { testEnergyPotential[float64](t, 1e-12) })
}

func testEnergyPotential[F Float](t *testing.T, tol float64) {
	const g = GCosmo * 1e6
	param := map[string]float64{"mp": 1e6, "eps": 8, "a": 0.5}
	cases := []struct {
		name string
		x    [][3]F
		x0   [3]F
		ok   []bool
		opt  EnergyOptions
		want []float64
	}{
		{name: "default spherical self", x: [][3]F{{0, 0, 0}}, ok: []bool{true}, want: []float64{-g / 4}},
		{name: "explicit spherical", x: [][3]F{{0, 0, 0}, {3, 0, 0}}, ok: []bool{true, true}, opt: EnergyOptions{PotentialMethod: Spherical}, want: []float64{-g * (1.0/4 + 1.0/5), -2 * g / 5}},
		{name: "tree self", x: [][3]F{{0, 0, 0}}, ok: []bool{true}, opt: EnergyOptions{PotentialMethod: Tree}, want: []float64{0}},
		{name: "tree pair", x: [][3]F{{0, 0, 0}, {3, 0, 0}}, ok: []bool{true, true}, opt: EnergyOptions{PotentialMethod: Tree}, want: []float64{-g / 5, -g / 5}},
		{name: "tree translated", x: [][3]F{{10, 2, -1}, {13, 2, -1}}, x0: [3]F{100, 50, 20}, ok: []bool{true, true}, opt: EnergyOptions{PotentialMethod: Tree}, want: []float64{-g / 5, -g / 5}},
		{name: "tree masked", x: [][3]F{{3, 0, 0}, {100, 0, 0}, {0, 0, 0}}, ok: []bool{true, false, true}, opt: EnergyOptions{PotentialMethod: Tree}, want: []float64{-g / 5, 0, -g / 5}},
		{name: "tree all false", x: [][3]F{{0, 0, 0}}, ok: []bool{false}, opt: EnergyOptions{PotentialMethod: Tree}, want: []float64{0}},
		{name: "tree empty", opt: EnergyOptions{PotentialMethod: Tree}, want: []float64{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EnergyPotential(param, tc.x, tc.x0, tc.ok, tc.opt)
			// Each input particle must retain its output index.
			if len(got) != len(tc.want) {
				t.Fatalf("energyPotential(%v, mask %v, method %d): got length %d, want %d",
					tc.x, tc.ok, tc.opt.PotentialMethod, len(got), len(tc.want))
			}
			for i := range got {
				// Zero potentials must be exact; nonzero values allow rounding.
				if math.IsNaN(float64(got[i])) || math.Abs(float64(got[i])-tc.want[i]) > tol*math.Abs(tc.want[i]) {
					t.Errorf("energyPotential(%v, mask %v, method %d) particle %d: got %g, want %g",
						tc.x, tc.ok, tc.opt.PotentialMethod, i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestTreeOptions(t *testing.T) {
	x := make([][3]float64, 40)
	ok := make([]bool, len(x))
	for i := range x {
		x[i] = [3]float64{float64((i * 17) % 41), float64(i % 7), float64(i % 3)}
		ok[i] = true
	}
	param := map[string]float64{"mp": 2e6, "eps": 0.01, "a": 0.5}
	for _, tc := range []struct {
		name string
		opt  gravitree.TreeOptions
	}{
		{name: "single leaf", opt: gravitree.TreeOptions{LeafSize: len(x)}},
		{name: "many leaves", opt: gravitree.TreeOptions{LeafSize: 1, Criteria: gravitree.BarnesHut, Theta: 1e-10}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := EnergyPotential(param, x, [3]float64{}, ok,
				EnergyOptions{PotentialMethod: Tree, TreeOptions: &tc.opt})
			for i := range x {
				want := 0.0
				for j := range x {
					if i == j {
						continue
					}
					r2 := math.Pow(param["eps"]*param["a"], 2)
					for dim := range 3 {
						dx := x[i][dim] - x[j][dim]
						r2 += dx * dx
					}
					want -= GCosmo * param["mp"] / math.Sqrt(r2)
				}
				// Tight opening and a single leaf must both match direct sums.
				if math.IsNaN(got[i]) || math.Abs(got[i]-want) > 1e-12*math.Abs(want) {
					t.Errorf("tree options %+v, particle %d at %v: got %g, want %g",
						tc.opt, i, x[i], got[i], want)
				}
			}
		})
	}
}

func TestEnergyPanic(t *testing.T) {
	for _, tc := range []struct {
		name string
		opt  EnergyOptions
		ok   []bool
	}{
		{name: "unknown method", opt: EnergyOptions{PotentialMethod: -1}, ok: []bool{true}},
		{name: "short tree mask", opt: EnergyOptions{PotentialMethod: Tree}},
		{name: "long tree mask", opt: EnergyOptions{PotentialMethod: Tree}, ok: []bool{true, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				// Invalid methods and mask lengths must be rejected.
				if got := recover(); got == nil {
					t.Errorf("energyPotential with method %d and mask %v for one particle: got no panic, want panic",
						tc.opt.PotentialMethod, tc.ok)
				}
			}()
			EnergyPotential(nil, [][3]float64{{0, 0, 0}}, [3]float64{}, tc.ok, tc.opt)
		})
	}
}

// AI-GENERATED-END
