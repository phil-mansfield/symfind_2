package candidates

// AI-GENERATED-BEGIN: v=1; task="test tracking benchmarks and spherical variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import "testing"

func TestSphericalVariants(t *testing.T) {
	part := &Particles{
		X: [][3]float32{{5, 0, 0}}, V: make([][3]float32, 1),
		ID: []int64{10}, Smooth: []bool{true},
	}
	for _, tc := range []struct {
		candidate Candidate
		method    PotentialMethodFlag
		mode      string
		want      bool
	}{
		{candidate: &VariantC{}, method: Tree, mode: "Variant-C"},
		{candidate: &VariantF{}, method: Tree, mode: "Variant-F"},
		{candidate: &VariantCS{}, method: Spherical, mode: "Variant-C", want: true},
		{candidate: &VariantFS{}, method: Spherical, mode: "Variant-F", want: true},
	} {
		cfg := variantAConfig(2)
		c := tc.candidate.Init(cfg, []int64{10}).(*VariantA)
		got := c.Find(cfg, part)
		// The existing spherical estimator includes the particle's own shell;
		// tree unbinding excludes self pairs, giving a distinct end-to-end test.
		if got.Ok != tc.want || c.potentialMethod() != tc.method ||
			c.trackingName() != tc.mode || c.Name() != tc.candidate.Name() {
			t.Errorf("%s: got Ok=%v, mass=%g, method=%v, mode=%s; want Ok=%v, method=%v, mode=%s",
				c.Name(), got.Ok, got.M, c.potentialMethod(), c.trackingName(),
				tc.want, tc.method, tc.mode)
		}
	}
}

func TestSphericalTracers(t *testing.T) {
	cfg := variantAConfig(2)
	c := (&VariantFS{}).Init(cfg, []int64{10}).(*VariantA)
	c.reliableIDs = []int64{10, 20, 30, 40}
	part := &Particles{
		X:  [][3]float32{{100, 0, 0}, {101, 0, 0}, {102, 0, 0}, {103, 0, 0}, {104, 0, 0}},
		V:  [][3]float32{{}, {}, {}, {100, 0, 0}, {}},
		ID: []int64{10, 20, 30, 40, 50}, Smooth: make([]bool, 5),
	}
	got := c.Find(cfg, part)
	// FS must follow saved IDs without smooth particles and remove the fast
	// tracer from both means, rather than falling back to a density search.
	if !got.Ok || got.X != [3]float64{101, 0, 0} || got.V != [3]float64{} {
		t.Errorf("VariantFS tracer removal: got x=%v, v=%v, Ok=%v; want x=[101 0 0], v=0, Ok=true",
			got.X, got.V, got.Ok)
	}
}

func TestInputCenter(t *testing.T) {
	cfg := variantAConfig(2)
	cfg.Floats["CenterX"] = []float64{110, 0, 0}
	cfg.Floats["CenterV"] = []float64{0, 0, 0}
	part := &Particles{
		X: [][3]float32{{100, 0, 0}, {101, 0, 0}, {102, 0, 0}},
		V: make([][3]float32, 3), ID: []int64{10, 20, 30},
		Smooth: make([]bool, 3),
	}
	got := (&InputCenter{}).Init(cfg, nil).Find(cfg, part)
	// Explicit centers bypass SPH/core voting and use all input particles.
	if !got.Ok || got.M != 3e8 || got.X != [3]float64{110, 0, 0} ||
		got.R50 != 9 {
		t.Errorf("InputCenter: got x=%v, mass=%g, R50=%g, Ok=%v; want x=[110 0 0], mass=3e8, R50=9, Ok=true",
			got.X, got.M, got.R50, got.Ok)
	}
}

// AI-GENERATED-END
