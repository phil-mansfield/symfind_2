package candidates

// AI-GENERATED-BEGIN: v=1; task="test remnant potential targets"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"testing"

	"github.com/phil-mansfield/gravitree"
)

func TestPotentialAt(t *testing.T) {
	t.Run("float32", func(t *testing.T) { testPotentialAt[float32](t, 2e-6) })
	t.Run("float64", func(t *testing.T) { testPotentialAt[float64](t, 1e-12) })
}

func testPotentialAt[F Float](t *testing.T, tol float64) {
	param := map[string]float64{"mp": 1 / GCosmo, "eps": 4, "a": 0.5}
	x := [][3]F{{1, 0, 0}, {3, 0, 0}, {0, 4, 0}}
	y := [][3]F{{0, 0, 0}, {2, 0, 0}, {0, 4, 0}, {8, 0, 0}}
	cases := []struct {
		name string
		x    [][3]F
		y    [][3]F
		opt  EnergyOptions
	}{
		{name: "spherical shells", x: x, y: y},
		{name: "tree direct", x: x, y: y, opt: EnergyOptions{PotentialMethod: Tree, TreeOptions: &gravitree.TreeOptions{LeafSize: len(x), Criteria: gravitree.BarnesHut, Theta: 1e-10}}},
		{name: "tree traversal", x: x, y: y, opt: EnergyOptions{PotentialMethod: Tree, TreeOptions: &gravitree.TreeOptions{LeafSize: 1, Criteria: gravitree.BarnesHut, Theta: 1e-10}}},
		{name: "empty spherical remnant", y: y},
		{name: "empty tree remnant", y: y, opt: EnergyOptions{PotentialMethod: Tree}},
		{name: "empty spherical targets", x: x},
		{name: "empty tree targets", x: x, opt: EnergyOptions{PotentialMethod: Tree}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EnergyPotentialAt(param, tc.x, tc.y, [3]F{}, tc.opt)
			// Every target must have an output, including an empty remnant.
			if len(got) != len(tc.y) {
				t.Fatalf("EnergyPotentialAt(%v, %v): got length %d, want %d",
					tc.x, tc.y, len(got), len(tc.y))
			}
			for i, target := range tc.y {
				want := 0.0
				for _, source := range tc.x {
					r2, sourceR2, targetR2 := 0.0, 0.0, 0.0
					for d := range 3 {
						s, y := float64(source[d]), float64(target[d])
						r2 += (s - y) * (s - y)
						sourceR2 += s * s
						targetR2 += y * y
					}
					if tc.opt.PotentialMethod == Spherical {
						r2 = max(sourceR2, targetR2)
					}
					want -= 1 / math.Sqrt(r2+4)
				}
				// Compare against independent pair or shell summation.
				if math.IsNaN(float64(got[i])) || math.Abs(float64(got[i])-want) > tol*max(1, math.Abs(want)) {
					t.Errorf("EnergyPotentialAt(%v) target %v method %d: got %g, want %g",
						tc.x, target, tc.opt.PotentialMethod, got[i], want)
				}
			}
		})
	}
}

// AI-GENERATED-END
