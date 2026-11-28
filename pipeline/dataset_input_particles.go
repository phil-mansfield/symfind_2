package pipeline

// AI-GENERATED-BEGIN: v=1; task="particle-skeleton-completion-notes"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
// Remaining work:
// - Define read arguments and particle data fields.
// - Define supported snapshot formats, particle selections, and units.
// - Add configuration, validation, and snapshot/file discovery.
// - Implement reading and decide whether writing is supported.
// - Validate against representative snapshot files.
// AI-GENERATED-END

type InputParticles struct {
	BaseDataset
}

var _ Dataset = &InputParticles{}

type InputParticlesArgs struct{}

type InputParticlesData struct{}

func (dset *InputParticles) Init(pipe *Pipeline) {
	dset.BaseDataset = BaseDataset{
		Pipeline: pipe,
		DsetName: "InputParticles",
		Dep:      "",
	}
}

func (dset *InputParticles) Configure(cfg *ConfigData) error {
	panic("NYI")
}

func (dset *InputParticles) Read(fname string, args, data any) error {
	panic("NYI")
}

func (dset *InputParticles) Write(fname string, args, data any) error {
	panic("NYI")
}
