package candidates

type Symfind2 struct {
}

func (finder *Symfind2) Init(cfg *Config, cores []int64) Candidate {
	panic("NYI")
}

func (finder *Symfind2) Find(cfg *Config, part *Particles) *Result {
	panic("NYI")
}

func (finder *Symfind2) Name() string {
	return "Symfind-2"
}
