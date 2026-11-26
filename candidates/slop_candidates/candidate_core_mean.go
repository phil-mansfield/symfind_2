package candidates

import "github.com/phil-mansfield/chimera/vec"

// CoreMean is a simple
type CoreMean struct {
	Cfg   *Config
	Cores []int64
}

func (c *CoreMean) Name() string {
	return "CoreMean"
}

func (c *CoreMean) Init(cfg *Config, cores []int64) Candidate {
	return &CoreMean{
		Cfg: cfg, Cores: cores,
	}
}

func (c *CoreMean) Find(cfg *Config, part *Particles) *Result {
	pCores := getCores(part, c.Cores)

	res := &Result{}
	for i := range pCores.X {
		for dim := range 3 {
			res.X[dim] += float64(pCores.X[i][dim])
			res.V[dim] += float64(pCores.V[i][dim])
		}
	}

	if len(pCores.X) > 0 {
		for dim := range 3 {
			res.X[dim] /= float64(len(pCores.X))
			res.V[dim] /= float64(len(pCores.V))
		}
		res.Ok = true
	} else {
		res.Ok = false
	}

	// Temporary hold-over
	res.M, res.R50 = float64(len(part.X)), 0
	res.IsMerged = false

	res.Names = []string{"Cores"}
	res.Particles = []Particles{*pCores}

	return res
}

func getCores(part *Particles, cores []int64) *Particles {
	ok := vec.Map(func(id int64) bool {
		return vec.Any(vec.EqualVS(cores, id))
	}, part.ID)

	return &Particles{
		X:      vec.Mask(part.X, ok),
		V:      vec.Mask(part.V, ok),
		ID:     vec.Mask(part.ID, ok),
		Smooth: vec.Mask(part.Smooth, ok),
	}
}

var _ Candidate = &CoreMean{} //
