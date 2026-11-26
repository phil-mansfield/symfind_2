package candidates

// AI-GENERATED-BEGIN: v=1; task="add iteration test candidate"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"

// TestCandidate reports its current iteration as the mass.
type TestCandidate struct {
	Cfg       *Config
	Cores     []int64
	Iteration float64
	// AI-GENERATED-BEGIN: v=1; task="configure test candidate increments"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	Increment float64
	// AI-GENERATED-END
}

func (c *TestCandidate) Name() string {
	return "TestCandidate"
}

func (c *TestCandidate) Init(cfg *Config, cores []int64) Candidate {
	// AI-GENERATED-BEGIN: v=1; task="configure test candidate increments"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	increment := 1.0
	if cfg != nil {
		if len(cfg.Ints["Increment"])+len(cfg.Bools["Increment"]) > 0 {
			panic("Increment must be a float")
		}
		if values := cfg.Floats["Increment"]; len(values) > 0 {
			increment = values[0]
		}
	}
	return &TestCandidate{
		Cfg: cfg, Cores: cores, Increment: increment,
	}
	// AI-GENERATED-END
}

func (c *TestCandidate) Find(cfg *Config, part *Particles) *Result {
	res := &Result{}
	res.M = c.Iteration
	res.Ok = true
	// AI-GENERATED-BEGIN: v=1; task="configure test candidate increments"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	increment := c.Increment
	if cfg != nil {
		if len(cfg.Ints["Increment"])+len(cfg.Bools["Increment"]) > 0 {
			panic("Increment must be a float")
		}
		if values := cfg.Floats["Increment"]; len(values) > 0 {
			increment = values[0]
		}
	}
	c.Iteration += increment
	// AI-GENERATED-END
	return res
}

var _ Candidate = &TestCandidate{}

// AI-GENERATED-END
