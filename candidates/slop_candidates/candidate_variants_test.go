package candidates

// AI-GENERATED-BEGIN: v=1; task="test shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"slices"
	"testing"
)

func TestVariantCVelocity(t *testing.T) {
	part := &Particles{
		X:  [][3]float32{{0, 0, 0}, {1, 0, 0}, {3, 0, 0}, {2, 0, 0}},
		V:  [][3]float32{{0, 0, 0}, {4, 0, 0}, {1000, 0, 0}, {3.2, 0, 0}},
		ID: []int64{10, 20, 30, 40}, Smooth: []bool{true, true, true, false},
	}
	for _, tc := range []struct {
		candidate Candidate
		want      float64
	}{
		{candidate: &VariantA{}, want: 3.2},
		{candidate: &VariantC{}, want: 4},
	} {
		cfg := variantAConfig(2)
		got := tc.candidate.Init(cfg, []int64{10, 20}).Find(cfg, part)
		// The inner initial-bound aperture contains only the particle at x=1.
		if !got.Ok || got.X != [3]float64{1, 0, 0} ||
			math.Abs(got.V[0]-tc.want) > 1e-12 || got.M != 3e8 {
			t.Errorf("%s: got %+v, want x=1, vx=%g, mass=3e8, Ok=true",
				tc.candidate.Name(), got, tc.want)
		}
	}
}

func TestVariantCFallback(t *testing.T) {
	cfg := variantAConfig(2)
	c := (&VariantC{}).Init(cfg, []int64{0}).(*VariantA)
	param := map[string]float64{"mp": 1e8, "eps": 1, "a": 1}
	for _, tc := range []struct {
		name string
		x    [][3]float64
		x0   [3]float64
	}{
		{name: "small remnant", x: [][3]float64{{0, 0, 0}, {1, 0, 0}}},
		{name: "empty aperture", x: [][3]float64{{0, 0, 0}, {2, 0, 0}, {4, 0, 0}}, x0: [3]float64{100, 0, 0}},
	} {
		v := make([][3]float64, len(tc.x))
		want := [3]float64{1, 2, 3}
		got := c.innerVelocity(param, tc.x, v, tc.x0, want,
			EnergyOptions{PotentialMethod: Tree})
		// Missing radius or an empty initial-bound aperture preserves SPH.
		if got != want {
			t.Errorf("VariantC %s: got velocity %v, want SPH %v", tc.name, got, want)
		}
	}
}

func TestKernelOptions(t *testing.T) {
	for _, tc := range []struct {
		candidate Candidate
		count     int
		want      int
	}{
		{candidate: &VariantA{}, want: 16},
		{candidate: &VariantD{}, want: 64},
		{candidate: &VariantE{}, want: 16},
		{candidate: &VariantE{}, count: 100, want: 25},
		{candidate: &VariantE{}, count: 101, want: 26},
	} {
		cfg := variantAConfig(16)
		c := tc.candidate.Init(cfg, []int64{0}).(*VariantA)
		c.reliableCount = tc.count
		got := c.neighborCount()
		// E uses the previous reliable count; D scales the default count.
		if got != tc.want || c.Name() != tc.candidate.Name() {
			t.Errorf("%s reliable count=%d: got k=%d, name=%s; want k=%d",
				tc.candidate.Name(), tc.count, got, c.Name(), tc.want)
		}
	}
	cfg := variantAConfig(16)
	cfg.Ints["SPHNeighbors"] = []int64{8}
	cfg.Floats["KernelNeighborMultiplier"] = []float64{2}
	c := (&VariantD{}).Init(cfg, []int64{0}).(*VariantA)
	// Named configuration overrides must replace both default factors.
	if got := c.neighborCount(); got != 16 {
		t.Errorf("VariantD configured neighbors: got %d, want 16", got)
	}
}

func trackingCloud(n int) *Particles {
	p := &Particles{X: make([][3]float32, n), V: make([][3]float32, n),
		ID: make([]int64, n), Smooth: make([]bool, n)}
	for i := range p.ID {
		p.X[i][0] = 100 + float32(i)/100
		p.ID[i], p.Smooth[i] = int64(i), true
	}
	return p
}

func TestReliableHistory(t *testing.T) {
	for _, candidate := range []Candidate{&VariantE{}, &VariantF{}} {
		cfg := variantAConfig(16)
		c := candidate.Init(cfg, []int64{0, 1}).(*VariantA)
		for _, tc := range []struct {
			n, want int
			merged  bool
		}{
			{n: 120, want: 120},
			{n: 80, want: 120},
			{n: 140, want: 120, merged: true},
			{n: 140, want: 140},
		} {
			part := trackingCloud(tc.n)
			cfg.Floats["HostX"] = []float64{1000, 0, 0}
			if tc.merged {
				cfg.Floats["HostX"] = []float64{100.6, 0, 0}
			}
			got := c.Find(cfg, part)
			// Small or merged snapshots must retain the last reliable state.
			if c.reliableCount != tc.want || got.IsMerged != tc.merged {
				t.Errorf("%s n=%d merged=%v: got saved count=%d, result=%+v; want count=%d",
					candidate.Name(), tc.n, tc.merged, c.reliableCount, got, tc.want)
			}
			if candidate.Name() == "Variant-F" {
				// F retains exactly the configured number of saved bound IDs.
				if len(c.reliableIDs) != 100 {
					t.Errorf("VariantF n=%d: got %d saved IDs, want 100", tc.n, len(c.reliableIDs))
				}
			}
		}
		other := candidate.Init(cfg, []int64{0, 1}).(*VariantA)
		// New branches must not inherit either reliable counts or tracer IDs.
		if other.reliableCount != 0 || len(other.reliableIDs) != 0 {
			t.Errorf("%s Init inherited count=%d, IDs=%v; want empty state",
				candidate.Name(), other.reliableCount, other.reliableIDs)
		}
	}
}

func TestVariantFTracers(t *testing.T) {
	cfg := variantAConfig(2)
	c := (&VariantF{}).Init(cfg, []int64{10}).(*VariantA)
	c.reliableIDs = []int64{10, 20, 30, 40}
	c.reliableCount = 100
	part := &Particles{
		X:  [][3]float32{{100, 0, 0}, {101, 0, 0}, {102, 0, 0}, {103, 0, 0}, {104, 0, 0}},
		V:  [][3]float32{{}, {}, {}, {80, 0, 0}, {}},
		ID: []int64{10, 20, 30, 40, 50}, Smooth: make([]bool, 5),
	}
	got := c.Find(cfg, part)
	// No smooth particles exist: only saved IDs can supply this center.
	// Tracer 40 escapes and nontracer 50 must not enter the final means.
	if !got.Ok || got.X != [3]float64{101, 0, 0} ||
		got.V != [3]float64{} ||
		!slices.Equal(got.Particles[0].ID, []int64{10, 20, 30, 50}) {
		t.Errorf("VariantF tracer removal: got %+v, want x=101, v=0, bound IDs [10 20 30 50]", got)
	}
}

func TestVariantFRecovery(t *testing.T) {
	for _, tracer := range []int64{99, 30} {
		cfg := variantAConfig(2)
		c := (&VariantF{}).Init(cfg, []int64{10, 20}).(*VariantA)
		c.reliableIDs = []int64{tracer}
		part := &Particles{
			X:  [][3]float32{{0, 0, 0}, {1, 0, 0}, {3, 0, 0}},
			V:  [][3]float32{{}, {}, {1000, 0, 0}},
			ID: []int64{10, 20, 30}, Smooth: []bool{true, true, true},
		}
		want := (&VariantA{}).Init(cfg, []int64{10, 20}).Find(cfg, part)
		got := c.Find(cfg, part)
		// Missing tracers and tracers all removed by unbinding both restart A.
		if got.X != want.X || got.V != want.V || got.M != want.M ||
			got.Ok != want.Ok {
			t.Errorf("VariantF saved tracer=%d: got %+v, want A %+v", tracer, got, want)
		}
	}
}

func TestVariantFRanking(t *testing.T) {
	cfg := variantAConfig(1)
	cfg.Ints["ReliableMinBoundParticles"] = []int64{4}
	cfg.Ints["TrackedCoreParticles"] = []int64{2}
	c := (&VariantF{}).Init(cfg, []int64{10, 20}).(*VariantA)
	part := &Particles{
		X: [][3]float32{{0, 0, 0}, {1, 0, 0}, {10, 0, 0}, {11, 0, 0}},
		V: make([][3]float32, 4), ID: []int64{10, 20, 30, 40},
		Smooth: []bool{true, true, true, true},
	}
	c.Find(cfg, part)
	got := slices.Clone(c.reliableIDs)
	slices.Sort(got)
	want := []int64{20, 30}
	// The two interior particles have the deepest pair-summed potentials;
	// no kinetic energy distinguishes them, and neither infall order nor ID
	// order should replace the actual energy ranking.
	if !slices.Equal(got, want) {
		t.Errorf("VariantF most-bound IDs: got %v, want %v", got, want)
	}
}

// AI-GENERATED-END
