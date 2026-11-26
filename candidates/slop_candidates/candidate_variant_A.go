package candidates

import (
	"math"
	"slices"

	"github.com/phil-mansfield/chimera/vec"
	"github.com/phil-mansfield/gravitree"
)

// VariantA is similar to Symfind-1 in broad structure, but allows for changes
// based on performance improvements, algorithm fixes, and simplifications.
type VariantA struct {
	TreeOptions *gravitree.TreeOptions
	// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	Cores   []int64
	MP, Eps float64
	K       int
	// AI-GENERATED-END
	// AI-GENERATED-BEGIN: v=1; task="implement shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	Options       TrackingOptions
	variant       string
	reliableCount int
	reliableIDs   []int64
	// AI-GENERATED-END
}

func (c *VariantA) Init(cfg *Config, cores []int64) Candidate {
	// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	// mp is in Msun; eps is in comoving kpc. k counts other neighbors.
	a := &VariantA{
		Cores: slices.Clone(cores),
		MP:    cfg.Floats["mp"][0],
		Eps:   cfg.Floats["eps"][0],
		K:     16,
		TreeOptions: &gravitree.TreeOptions{
			LeafSize: 16,
			Criteria: gravitree.PKDGRAV3,
			Theta:    0.7,
			Order:    gravitree.Monopole,
		},
	}
	if k := cfg.Ints["k"]; len(k) > 0 {
		a.K = int(k[0])
	}
	if a.K < 1 || a.MP <= 0 || a.Eps < 0 {
		panic("VariantA requires k >= 1, mp > 0, and eps >= 0")
	}
	// AI-GENERATED-BEGIN: v=1; task="implement shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	a.variant = c.Name()
	a.Options = trackingOptions(cfg, a.variant)
	a.K = a.Options.SPHNeighbors
	// AI-GENERATED-END
	return a
	// AI-GENERATED-END
}

func (c *VariantA) Find(cfg *Config, part *Particles) *Result {
	// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if len(part.X) != len(part.V) || len(part.ID) != len(part.X) ||
		len(part.Smooth) != len(part.X) {
		panic("VariantA requires matching x, v, ID, and Smooth arrays")
	}
	res := &Result{}
	if len(part.X) == 0 {
		return res
	}

	// Keep coincident groups within leaves: gravitree cannot split them.
	allX, allV := V32ToV64(part.X), V32ToV64(part.V)
	treeOpt := *c.TreeOptions
	if len(allX) > treeOpt.LeafSize {
		counts := make(map[[3]float64]int, len(allX))
		for _, p := range allX {
			counts[p]++
			treeOpt.LeafSize = max(treeOpt.LeafSize, counts[p])
		}
	}

	// Unbinding uses all valid input particles in the same physical frame.
	param := map[string]float64{
		"mp": c.MP, "eps": c.Eps, "a": cfg.Floats["a"][0],
	}
	if param["a"] <= 0 {
		panic("VariantA requires a positive scale factor")
	}
	// AI-GENERATED-BEGIN: v=1; task="implement shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	opt := EnergyOptions{PotentialMethod: c.potentialMethod(), TreeOptions: &treeOpt,
		UpdateMethod: InputOnly}
	diagnosticIDs := c.Cores
	found := false
	if c.trackingName() == "Variant-F" && len(c.reliableIDs) > 0 {
		opt.CenterMask = particleMask(part.ID, c.reliableIDs)
		var n int
		res.X, n = maskedMean(allX, opt.CenterMask)
		res.V, _ = maskedMean(allV, opt.CenterMask)
		if n > 0 {
			found = true
			opt.UpdateMethod = UpdateByMask
			diagnosticIDs = c.reliableIDs
		}
	}
	// AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if c.Name() == "InputCenter" {
		for key, dst := range map[string]*[3]float64{
			"CenterX": &res.X, "CenterV": &res.V,
		} {
			if len(cfg.Floats[key]) != 3 {
				panic("InputCenter requires three " + key + " coordinates")
			}
			copy(dst[:], cfg.Floats[key])
		}
		found = true
	}
	// AI-GENERATED-END
	if !found {
		res.X, res.V, found = c.sphCenter(part, treeOpt, c.neighborCount())
		if !found {
			return &Result{}
		}
	}
	if c.trackingName() == "Variant-C" {
		res.V = c.innerVelocity(param, allX, allV, res.X, res.V, opt)
	}
	ok, x0, v0 := IterativeUnbinding(param, allX, allV, res.X, res.V, opt)
	if opt.UpdateMethod == UpdateByMask {
		survivors := make([]bool, len(ok))
		for i := range ok {
			survivors[i] = ok[i] && opt.CenterMask[i]
		}
		if _, n := maskedMean(allX, survivors); n == 0 {
			// Losing every historical tracer restarts this snapshot with A.
			res.X, res.V, found = c.sphCenter(part, treeOpt, c.K)
			if !found {
				return &Result{}
			}
			opt.UpdateMethod, opt.CenterMask = InputOnly, nil
			diagnosticIDs = c.Cores
			ok, x0, v0 = IterativeUnbinding(param, allX, allV,
				res.X, res.V, opt)
		}
	}
	res.X, res.V = x0, v0
	// AI-GENERATED-END
	bound := Particles{
		X: vec.Mask(part.X, ok), V: vec.Mask(part.V, ok),
		ID: vec.Mask(part.ID, ok), Smooth: vec.Mask(part.Smooth, ok),
	}
	res.M = float64(len(bound.ID)) * c.MP
	res.Ok = len(bound.ID) > 0
	// Match the catalogue's small-remnant convention for half-mass radii.
	// AI-GENERATED-BEGIN: v=1; task="implement shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	res.R50 = boundRadius(allX, ok, res.X, c.Options.MinRadiusParticles)
	// AI-GENERATED-END
	// AI-GENERATED-BEGIN: v=1; task="add VariantA snapshot merger detection"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	// HostX uses the particle frame and physical kpc. The default origin
	// matches symlib's host-centered particle coordinates.
	host := [3]float64{}
	if x, supplied := cfg.Floats["HostX"]; supplied {
		if len(x) != 3 {
			panic("VariantA requires three HostX coordinates")
		}
		copy(host[:], x)
	}
	res.IsMerged = res.Ok &&
		math.Sqrt(distance2(res.X, host)) <=
			res.R50*c.Options.MergerRadiusMultiplier
	res.Ok = res.Ok && !res.IsMerged
	// AI-GENERATED-END
	res.Names = []string{"Bound", "Cores"}
	// AI-GENERATED-BEGIN: v=1; task="implement shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	res.Particles = []Particles{bound, *getCores(part, diagnosticIDs)}
	c.remember(part, ok, res, param, allX, allV, opt)
	// AI-GENERATED-END
	return res
	// AI-GENERATED-END
}

func (c *VariantA) Name() string {
	// AI-GENERATED-BEGIN: v=1; task="implement shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if c.variant != "" {
		return c.variant
	}
	// AI-GENERATED-END
	return "Variant-A"
}
