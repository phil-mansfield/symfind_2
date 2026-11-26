package candidates

// AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"

// InputCenter exposes the shared fixed-center tree unbinding to Python.
// Find requires CenterX and CenterV in the particle frame. It performs no
// density/peak search; the benchmark's Python Subfind supplies the center.
type InputCenter struct{ VariantA }

func (c *InputCenter) Name() string { return "InputCenter" }

func (c *InputCenter) Init(cfg *Config, cores []int64) Candidate {
	return (&VariantA{variant: c.Name()}).Init(cfg, cores)
}

// AI-GENERATED-END
