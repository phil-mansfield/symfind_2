package candidates

// AI-GENERATED-BEGIN: v=1; task="implement shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"cmp"
	"math"
	"slices"

	"github.com/phil-mansfield/chimera/vec"
	"github.com/phil-mansfield/gravitree"
)

// TrackingOptions contains the tuning parameters shared by A/C/D/E/F.
// Config keys have the same names as these fields. Counts are integers; the
// multiplier and fractions are floats. SPHNeighbors also accepts the old k key.
type TrackingOptions struct {
	SPHNeighbors                int
	KernelNeighborMultiplier    float64
	InnerVelocityRadiusFraction float64
	ReliableMinBoundParticles   int
	ReliableKernelFraction      float64
	TrackedCoreParticles        int
	MinRadiusParticles          int
	MergerRadiusMultiplier      float64
	LinearNeighborThreshold     int
}

func trackingOptions(cfg *Config, name string) TrackingOptions {
	o := TrackingOptions{
		SPHNeighbors: 16, KernelNeighborMultiplier: 1,
		InnerVelocityRadiusFraction: 0.5, ReliableMinBoundParticles: 100,
		ReliableKernelFraction: 0.25, TrackedCoreParticles: 100,
		MinRadiusParticles: 3, MergerRadiusMultiplier: 1,
		LinearNeighborThreshold: 128,
	}
	if name == "Variant-D" {
		o.KernelNeighborMultiplier = 4
	}
	if k := cfg.Ints["k"]; len(k) > 0 {
		o.SPHNeighbors = int(k[0])
	}
	for key, dst := range map[string]*int{
		"SPHNeighbors":              &o.SPHNeighbors,
		"ReliableMinBoundParticles": &o.ReliableMinBoundParticles,
		"TrackedCoreParticles":      &o.TrackedCoreParticles,
		"MinRadiusParticles":        &o.MinRadiusParticles,
		"LinearNeighborThreshold":   &o.LinearNeighborThreshold,
	} {
		if value := cfg.Ints[key]; len(value) > 0 {
			*dst = int(value[0])
		}
		if *dst < 1 {
			panic(key + " must be positive")
		}
	}
	for key, dst := range map[string]*float64{
		"KernelNeighborMultiplier":    &o.KernelNeighborMultiplier,
		"InnerVelocityRadiusFraction": &o.InnerVelocityRadiusFraction,
		"ReliableKernelFraction":      &o.ReliableKernelFraction,
		"MergerRadiusMultiplier":      &o.MergerRadiusMultiplier,
	} {
		if value := cfg.Floats[key]; len(value) > 0 {
			*dst = value[0]
		}
		if *dst <= 0 || math.IsNaN(*dst) || math.IsInf(*dst, 0) {
			panic(key + " must be finite and positive")
		}
	}
	if o.ReliableKernelFraction > 1 || o.InnerVelocityRadiusFraction > 1 {
		panic("Tracking radius and particle fractions must not exceed one")
	}
	return o
}

type VariantC struct{ VariantA }
type VariantD struct{ VariantA }
type VariantE struct{ VariantA }
type VariantF struct{ VariantA }

// AI-GENERATED-BEGIN: v=1; task="add spherical tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
type VariantCS struct{ VariantA }
type VariantFS struct{ VariantA }

func (c *VariantCS) Name() string { return "Variant-CS" }
func (c *VariantFS) Name() string { return "Variant-FS" }

func (c *VariantCS) Init(cfg *Config, cores []int64) Candidate {
	return (&VariantA{variant: c.Name()}).Init(cfg, cores)
}
func (c *VariantFS) Init(cfg *Config, cores []int64) Candidate {
	return (&VariantA{variant: c.Name()}).Init(cfg, cores)
}

func (c *VariantA) trackingName() string {
	switch c.Name() {
	case "Variant-CS":
		return "Variant-C"
	case "Variant-FS":
		return "Variant-F"
	default:
		return c.Name()
	}
}

func (c *VariantA) potentialMethod() PotentialMethodFlag {
	if c.Name() == "Variant-CS" || c.Name() == "Variant-FS" {
		return Spherical
	}
	return Tree
}

// AI-GENERATED-END

func (c *VariantC) Name() string { return "Variant-C" }
func (c *VariantD) Name() string { return "Variant-D" }
func (c *VariantE) Name() string { return "Variant-E" }
func (c *VariantF) Name() string { return "Variant-F" }

func (c *VariantC) Init(cfg *Config, cores []int64) Candidate {
	return (&VariantA{variant: c.Name()}).Init(cfg, cores)
}
func (c *VariantD) Init(cfg *Config, cores []int64) Candidate {
	return (&VariantA{variant: c.Name()}).Init(cfg, cores)
}
func (c *VariantE) Init(cfg *Config, cores []int64) Candidate {
	return (&VariantA{variant: c.Name()}).Init(cfg, cores)
}
func (c *VariantF) Init(cfg *Config, cores []int64) Candidate {
	return (&VariantA{variant: c.Name()}).Init(cfg, cores)
}

func (c *VariantA) neighborCount() int {
	k := float64(c.K) * c.Options.KernelNeighborMultiplier
	if c.Name() == "Variant-E" && c.reliableCount > 0 {
		k = float64(c.reliableCount) * c.Options.ReliableKernelFraction
	}
	return max(1, int(math.Ceil(k)))
}

func (c *VariantA) sphCenter(part *Particles, opt gravitree.TreeOptions,
	k int) (x0, v0 [3]float64, found bool) {
	x := V32ToV64(vec.Mask(part.X, part.Smooth))
	v := V32ToV64(vec.Mask(part.V, part.Smooth))
	ids := vec.Mask(part.ID, part.Smooth)
	if len(x) == 0 || len(c.Cores) == 0 {
		return x0, v0, false
	}
	tree := gravitree.NewTree(x, opt)
	var rho []float64
	var owners []int
	if k >= c.Options.LinearNeighborThreshold {
		query := &largeNeighbors{tree: tree, x: x, k: k}
		rho = largeKernelDensity(query)
		owners = peakOwnersByNeighbors(x, rho, k, nil, query.neighbors)
	} else {
		rho = DensityKNN_M4(tree, x, k)
		owners = PeakOwners(tree, x, rho, k)
	}
	peak := VotePeak(ids, owners, c.Cores)
	if peak < 0 {
		return x0, v0, false
	}
	idx := otherNeighbors(tree, x, peak, k, nil)
	r := make([]float64, len(idx)+1)
	vel := make([][3]float64, len(r))
	vel[0] = v[peak]
	for i, j := range idx {
		r[i+1] = math.Sqrt(distance2(x[peak], x[j]))
		vel[i+1] = v[j]
	}
	return x[peak], M4VectorAverage(r, vel, 3), true
}

func boundRadius(x [][3]float64, ok []bool, x0 [3]float64,
	minParticles int) float64 {
	r := CalcR(vec.Mask(x, ok), x0)
	if len(r) < minParticles {
		return 0
	}
	slices.Sort(r)
	return (r[(len(r)-1)/2] + r[len(r)/2]) / 2
}

func particleMask(ids, selected []int64) []bool {
	set := make(map[int64]bool, len(selected))
	for _, id := range selected {
		set[id] = true
	}
	ok := make([]bool, len(ids))
	for i, id := range ids {
		ok[i] = set[id]
	}
	return ok
}

func maskedMean(x [][3]float64, ok []bool) (mean [3]float64, n int) {
	for i, p := range x {
		if ok[i] {
			n++
			for d := range mean {
				mean[d] += p[d]
			}
		}
	}
	if n > 0 {
		for d := range mean {
			mean[d] /= float64(n)
		}
	}
	return mean, n
}

func (c *VariantA) innerVelocity(param map[string]float64,
	x, v [][3]float64, x0, sphV [3]float64,
	opt EnergyOptions) [3]float64 {
	// This preliminary pass estimates the aperture; final unbinding restarts
	// from all particles after choosing the velocity center.
	opt.Loops = 1
	ok, _, _ := IterativeUnbinding(param, x, v, x0, sphV, opt)
	r50 := boundRadius(x, ok, x0, c.Options.MinRadiusParticles)
	if r50 == 0 {
		return sphV
	}
	radius := r50 * c.Options.InnerVelocityRadiusFraction
	for i := range ok {
		ok[i] = ok[i] && distance2(x[i], x0) <= radius*radius
	}
	mean, n := maskedMean(v, ok)
	if n == 0 {
		return sphV
	}
	return mean
}

func (c *VariantA) remember(part *Particles, ok []bool, res *Result,
	param map[string]float64, x, v [][3]float64, opt EnergyOptions) {
	n := 0
	for _, bound := range ok {
		if bound {
			n++
		}
	}
	if !res.Ok || n < c.Options.ReliableMinBoundParticles {
		return
	}
	c.reliableCount = n
	if c.trackingName() != "Variant-F" {
		return
	}
	energy := energyPotential(param, x, res.X, ok, opt)
	UToE(energy, v, res.V)
	order := make([]int, 0, n)
	for i, bound := range ok {
		if bound {
			order = append(order, i)
		}
	}
	slices.SortFunc(order, func(i, j int) int {
		if rank := cmp.Compare(energy[i], energy[j]); rank != 0 {
			return rank
		}
		return cmp.Compare(part.ID[i], part.ID[j])
	})
	c.reliableIDs = make([]int64, min(c.Options.TrackedCoreParticles, n))
	for i := range c.reliableIDs {
		c.reliableIDs[i] = part.ID[order[i]]
	}
}

// AI-GENERATED-END
