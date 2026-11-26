package candidates

// AI-GENERATED-BEGIN: v=1; task="implement VariantB Rockstar unbinding"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"slices"

	"github.com/phil-mansfield/chimera/vec"
)

// VariantB unbinds tracked particles starting at the Rockstar center.
// Init expects RockstarX and RockstarV flattened in snapshot-major order,
// RockstarOk for each snapshot, mp in Msun, and eps in comoving kpc.
// Find expects snap and the scale factor a. Positions are physical kpc and
// velocities are km/s, both in the same frame as the tracked particles.
type VariantB struct {
	RockstarX, RockstarV [][3]float64
	RockstarOk           []bool
	MP, Eps              float64
	EnergyOptions        EnergyOptions
}

func (c *VariantB) Name() string {
	return "Variant-B"
}

func (c *VariantB) Init(cfg *Config, cores []int64) Candidate {
	ok := cfg.Bools["RockstarOk"]
	x, v := cfg.Floats["RockstarX"], cfg.Floats["RockstarV"]
	if len(x) != 3*len(ok) || len(v) != len(x) {
		panic("VariantB requires one Rockstar position and velocity per snapshot")
	}
	b := &VariantB{
		RockstarX:  make([][3]float64, len(ok)),
		RockstarV:  make([][3]float64, len(ok)),
		RockstarOk: slices.Clone(ok),
		MP:         cfg.Floats["mp"][0],
		Eps:        cfg.Floats["eps"][0],
		// Edit these defaults to change the unbinding method.
		EnergyOptions: EnergyOptions{
			PotentialMethod: Spherical,
			TreeOptions:     nil,
			UpdateMethod:    InputOnly,
			Loops:           0,
			CoreCount:       32,
			CoreFraction:    0,
		},
	}
	for i := range ok {
		copy(b.RockstarX[i][:], x[3*i:3*i+3])
		copy(b.RockstarV[i][:], v[3*i:3*i+3])
	}
	return b
}

func (c *VariantB) Find(cfg *Config, part *Particles) *Result {
	snap := cfg.Ints["snap"][0]
	res := &Result{}
	if !c.RockstarOk[snap] {
		return res
	}
	res.X, res.V = c.RockstarX[snap], c.RockstarV[snap]
	param := map[string]float64{
		"mp": c.MP, "eps": c.Eps, "a": cfg.Floats["a"][0],
	}
	x, v := V32ToV64(part.X), V32ToV64(part.V)
	ok, x0, v0 := IterativeUnbinding(param, x, v, res.X, res.V,
		c.EnergyOptions)
	res.X, res.V = x0, v0
	bound := Particles{
		X: vec.Mask(part.X, ok), V: vec.Mask(part.V, ok),
		ID:     vec.Mask(part.ID, ok),
		Smooth: vec.Mask(part.Smooth, ok),
	}
	res.M = float64(len(bound.X)) * c.MP
	res.Ok = len(bound.X) > 0
	res.Names, res.Particles = []string{"Bound"}, []Particles{bound}
	if res.Ok {
		r := CalcR(vec.Mask(x, ok), res.X)
		slices.Sort(r)
		res.R50 = (r[(len(r)-1)/2] + r[len(r)/2]) / 2
	}
	return res
}

var _ Candidate = &VariantB{}

// AI-GENERATED-END
