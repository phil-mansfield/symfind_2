package candidates

// AI-GENERATED-BEGIN: v=1; task="test VariantB and unbinding mechanics"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"slices"
	"testing"
)

func TestVariantB(t *testing.T) {
	cfg := &Config{
		Floats: map[string][]float64{
			"RockstarX": {10, 0, 0, -1, -1, -1, 20, 0, 0},
			"RockstarV": {4, 0, 0, -1, -1, -1, 8, 0, 0},
			"mp":        {1e6}, "eps": {1},
		},
		Bools: map[string][]bool{"RockstarOk": {true, false, true}},
	}
	c := (&VariantB{}).Init(cfg, nil).(*VariantB)
	other := (&VariantB{}).Init(cfg, nil).(*VariantB)
	c.RockstarX[0][0] = 11
	// Each halo instance must own an independent Rockstar trajectory.
	if got, want := other.RockstarX[0][0], 10.0; got != want {
		t.Errorf("initializing two VariantB instances: got second center %g, want %g", got, want)
	}
	c.RockstarX[0][0] = 10
	for _, tc := range []struct {
		name string
		snap int64
		x, v float32
		ok   bool
	}{
		{name: "first snapshot", snap: 0, x: 10, v: 4, ok: true},
		{name: "missing Rockstar", snap: 1},
		{name: "later snapshot", snap: 2, x: 20, v: 8, ok: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var part *Particles
			if tc.ok {
				part = &Particles{
					X:      [][3]float32{{tc.x - 1, 0, 0}, {tc.x + 1, 0, 0}, {tc.x, 0, 0}},
					V:      [][3]float32{{tc.v, 0, 0}, {tc.v, 0, 0}, {100, 0, 0}},
					ID:     []int64{1, 2, 3},
					Smooth: []bool{true, false, true},
				}
			}
			got := c.Find(&Config{
				Ints:   map[string][]int64{"snap": {tc.snap}},
				Floats: map[string][]float64{"a": {1}},
			}, part)
			want := 0.0
			if tc.ok {
				want = 2e6
			}
			// Absent Rockstar haloes have zero mass and are not detections.
			if got.M != want || got.Ok != tc.ok || got.IsMerged {
				t.Fatalf("VariantB snapshot %d: got mass %g, ok %v, merged %v; want mass %g, ok %v, merged false",
					tc.snap, got.M, got.Ok, got.IsMerged, want, tc.ok)
			}
			// Present haloes must use this snapshot's Rockstar phase space.
			if tc.ok && (got.X != [3]float64{float64(tc.x), 0, 0} ||
				got.V != [3]float64{float64(tc.v), 0, 0} || got.R50 != 1 ||
				!slices.Equal(got.Particles[0].ID, []int64{1, 2})) {
				t.Errorf("VariantB snapshot %d: got %+v; want center (%g, %g), R50 1, bound IDs [1 2]",
					tc.snap, got, tc.x, tc.v)
			}
		})
	}
}

func TestUnbinding(t *testing.T) {
	param := map[string]float64{"mp": 1 / GCosmo, "eps": 0, "a": 1}
	for _, tc := range []struct {
		name string
		opt  EnergyOptions
		want []bool
	}{
		{name: "convergence", want: []bool{true, false, false}},
		{name: "one evaluation", opt: EnergyOptions{Loops: 1}, want: []bool{true, true, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := [][3]float64{{1, 0, 0}, {2, 0, 0}, {3, 0, 0}}
			v := [][3]float64{{0, 0, 0}, {math.Sqrt(2.2), 0, 0}, {10, 0, 0}}
			got, _, _ := IterativeUnbinding(param, x, v, [3]float64{},
				[3]float64{}, tc.opt)
			// Removing the outer particle causes a second particle to unbind.
			if !slices.Equal(got, tc.want) {
				t.Errorf("IterativeUnbinding(x=%v, v=%v, Loops=%d): got %v, want %v",
					x, v, tc.opt.Loops, got, tc.want)
			}
		})
	}
	param["eps"] = 1
	for _, tc := range []struct {
		name string
		x    [][3]float64
		v    [][3]float64
		opt  EnergyOptions
		want []bool
		x0   [3]float64
	}{
		{name: "empty", want: []bool{}, x0: [3]float64{10, 0, 0}},
		{name: "all unbound", x: [][3]float64{{0, 0, 0}}, v: [][3]float64{{100, 0, 0}}, want: []bool{false}, x0: [3]float64{10, 0, 0}},
		{name: "mean center", x: [][3]float64{{0, 0, 0}, {2, 0, 0}}, v: make([][3]float64, 2), opt: EnergyOptions{UpdateMethod: UpdateByMean}, want: []bool{true, true}, x0: [3]float64{1, 0, 0}},
		{name: "core larger than remnant", x: [][3]float64{{0, 0, 0}, {2, 0, 0}}, v: make([][3]float64, 2), opt: EnergyOptions{UpdateMethod: UpdateByCore, CoreCount: 32}, want: []bool{true, true}, x0: [3]float64{1, 0, 0}},
		{name: "tree self unbound", x: [][3]float64{{0, 0, 0}}, v: [][3]float64{{0, 0, 0}}, opt: EnergyOptions{PotentialMethod: Tree}, want: []bool{false}, x0: [3]float64{10, 0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, x0, v0 := IterativeUnbinding(param, tc.x, tc.v,
				[3]float64{10, 0, 0}, [3]float64{}, tc.opt)
			// Empty remnants terminate, and center updates must be returned.
			if !slices.Equal(got, tc.want) || x0 != tc.x0 || v0 != [3]float64{} {
				t.Errorf("IterativeUnbinding(%v, %v, options %+v): got mask %v, x0 %v, v0 %v; want %v, %v, [0 0 0]",
					tc.x, tc.v, tc.opt, got, x0, v0, tc.want, tc.x0)
			}
		})
	}
}

// AI-GENERATED-END
