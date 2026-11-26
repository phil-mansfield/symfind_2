package candidates

// AI-GENERATED-BEGIN: v=1; task="test VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"slices"
	"testing"
)

func variantAConfig(k int64) *Config {
	return &Config{
		Ints: map[string][]int64{"k": {k}},
		Floats: map[string][]float64{
			"mp": {1e8}, "eps": {1}, "a": {1}, "HostX": {1000, 0, 0},
		},
	}
}

func TestVariantA(t *testing.T) {
	part := &Particles{
		X:  [][3]float32{{0, 0, 0}, {1, 0, 0}, {3, 0, 0}, {2, 0, 0}},
		V:  [][3]float32{{0, 0, 0}, {4, 0, 0}, {1000, 0, 0}, {3.2, 0, 0}},
		ID: []int64{10, 20, 30, 40}, Smooth: []bool{true, true, true, false},
	}
	for _, tc := range []struct {
		name  string
		cores []int64
		want  bool
	}{
		{name: "smooth center and all-particle mass", cores: []int64{10, 20}, want: true},
		{name: "missing voter", cores: []int64{10, 99}},
		{name: "non-smooth voter", cores: []int64{10, 40}},
		{name: "duplicate voter", cores: []int64{20, 20}},
		{name: "no voters"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := variantAConfig(2)
			c := (&VariantA{}).Init(cfg, tc.cores)
			got := c.Find(cfg, part)
			// Ineligible voters must prevent a detection rather than change voters.
			if got.Ok != tc.want {
				t.Fatalf("VariantA cores=%v: got Ok=%v, want %v", tc.cores, got.Ok, tc.want)
			}
			if !tc.want {
				// Rejected votes must not report bound mass.
				if got.M != 0 {
					t.Errorf("VariantA rejected cores=%v: got mass %g, want 0", tc.cores, got.M)
				}
				return
			}
			// Smooth-only density and SPH velocity select x=1 and v=3.2.
			if got.X != [3]float64{1, 0, 0} ||
				math.Abs(got.V[0]-3.2) > 1e-12 || got.V[1] != 0 || got.V[2] != 0 {
				t.Errorf("VariantA center: got x=%v, v=%v; want [1 0 0], [3.2 0 0]", got.X, got.V)
			}
			// The non-smooth particle remains bound; the fast smooth particle escapes.
			if got.M != 3e8 || got.R50 != 1 || got.IsMerged ||
				!slices.Equal(got.Particles[0].ID, []int64{10, 20, 40}) ||
				!slices.Equal(got.Particles[0].Smooth, []bool{true, true, false}) {
				t.Errorf("VariantA bound result: got %+v, want mass 3e8, R50 1, IDs [10 20 40], Smooth [true true false]", got)
			}
			// Core diagnostics must preserve the selected IDs and smooth masks.
			if !slices.Equal(got.Particles[1].ID, []int64{10, 20}) ||
				!slices.Equal(got.Particles[1].Smooth, []bool{true, true}) {
				t.Errorf("VariantA cores: got %+v, want IDs [10 20], Smooth [true true]", got.Particles[1])
			}
		})
	}
}

func TestVariantAVotes(t *testing.T) {
	part := &Particles{
		X: [][3]float32{{0, 0, 0}, {1, 0, 0}, {10, 0, 0}, {11, 0, 0}},
		V: make([][3]float32, 4), ID: []int64{10, 20, 30, 40},
		Smooth: []bool{true, true, true, true},
	}
	for _, tc := range []struct {
		cores []int64
		want  float64
	}{
		{cores: []int64{30, 40}, want: 10},
		{cores: []int64{30, 10}, want: 0},
	} {
		cfg := variantAConfig(1)
		got := (&VariantA{}).Init(cfg, tc.cores).Find(cfg, part)
		// Actual core IDs determine the basin; a vote tie favors the lower index.
		if !got.Ok || got.X != [3]float64{tc.want, 0, 0} || got.M != 4e8 {
			t.Errorf("VariantA cores=%v: got %+v, want x=[%g 0 0], mass 4e8, Ok=true", tc.cores, got, tc.want)
		}
	}
}

func TestVariantAEdges(t *testing.T) {
	for _, tc := range []struct {
		name   string
		n      int
		smooth bool
		want   bool
	}{
		{name: "empty"},
		{name: "no smooth", n: 3},
		{name: "single particle unbound", n: 1, smooth: true},
		{name: "coincident group exceeds leaf", n: 40, smooth: true, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			part := &Particles{X: make([][3]float32, tc.n),
				V: make([][3]float32, tc.n), ID: make([]int64, tc.n),
				Smooth: make([]bool, tc.n)}
			for i := range part.ID {
				part.ID[i], part.Smooth[i] = int64(i), tc.smooth
			}
			cfg := variantAConfig(16)
			got := (&VariantA{}).Init(cfg, []int64{0}).Find(cfg, part)
			want := 0.0
			if tc.want {
				want = float64(tc.n) * 1e8
			}
			// Zero extent must remain finite in the center and radius outputs.
			if got.Ok != tc.want || got.M != want || got.R50 != 0 ||
				got.X != [3]float64{} || got.V != [3]float64{} {
				t.Errorf("VariantA %s: got %+v, want mass %g, Ok=%v, zero center/radius", tc.name, got, want, tc.want)
			}
		})
	}
}

func TestVariantAInit(t *testing.T) {
	cores := []int64{10, 20}
	cfg := variantAConfig(2)
	prototype := &VariantA{}
	got := prototype.Init(cfg, cores).(*VariantA)
	other := prototype.Init(cfg, cores).(*VariantA)
	cores[0], other.Cores[0], other.TreeOptions.LeafSize = 99, 88, 32
	// Each branch owns its core IDs and tree options independently.
	if got == other || got == prototype || got.Cores[0] != 10 ||
		got.TreeOptions.LeafSize != 16 {
		t.Errorf("VariantA Init: got cores=%v, leaf=%d, want [10 20], leaf=16, independent instance", got.Cores, got.TreeOptions.LeafSize)
	}
}

// AI-GENERATED-END

// AI-GENERATED-BEGIN: v=1; task="test VariantA snapshot merger detection"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
func TestVariantAMergers(t *testing.T) {
	part := &Particles{
		X: [][3]float32{{0, 0, 0}, {1, 0, 0}, {3, 0, 0}},
		V: make([][3]float32, 3), ID: []int64{10, 20, 30},
		Smooth: []bool{true, true, true},
	}
	cfg := variantAConfig(2)
	c := (&VariantA{}).Init(cfg, []int64{10, 20})
	for _, tc := range []struct {
		name string
		host []float64
		want bool
	}{
		{name: "outside", host: []float64{3, 0, 0}},
		{name: "boundary", host: []float64{2, 0, 0}, want: true},
		{name: "inside", host: []float64{1.5, 0, 0}, want: true},
		{name: "outside in y", host: []float64{1, 2, 0}},
		{name: "host origin default", want: true},
		{name: "recovered next snapshot", host: []float64{3, 0, 0}},
	} {
		cfg.Floats["HostX"] = tc.host
		if tc.host == nil {
			delete(cfg.Floats, "HostX")
		}
		got := c.Find(cfg, part)
		// Each snapshot uses its current 3D distance, including the boundary.
		if got.IsMerged != tc.want || got.Ok == tc.want ||
			got.M != 3e8 || got.R50 != 1 {
			t.Errorf("VariantA %s: got %+v, want IsMerged=%v, Ok=%v, mass 3e8, R50=1",
				tc.name, got, tc.want, !tc.want)
		}
	}
}

func TestVariantASmallRadius(t *testing.T) {
	for _, n := range []int{1, 2} {
		part := &Particles{
			X: [][3]float32{{1, 0, 0}, {3, 0, 0}}[:n],
			V: make([][3]float32, n), ID: []int64{10, 20}[:n],
			Smooth: []bool{true, true}[:n],
		}
		cfg := variantAConfig(2)
		got := (&VariantA{}).Init(cfg, []int64{10}).Find(cfg, part)
		// Small remnants retain the zero-radius convention.
		if got.R50 != 0 || got.IsMerged || got.Ok != (n == 2) {
			t.Errorf("VariantA n=%d: got %+v, want R50=0, IsMerged=false, Ok=%v",
				n, got, n == 2)
		}
	}
}

// AI-GENERATED-END
