package pipeline

import "path"

// AI-GENERATED-BEGIN: v=1; task="particle-skeleton-completion-notes"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
// Remaining work:
// - Define layout data fields and read/write arguments.
// - Specify the on-disk schema and reference conventions.
// - Add configuration validation as requirements become concrete.
// - Implement reading and writing, including incremental output.
// - Validate with a round-trip check on a small layout.
// AI-GENERATED-END

type Layout struct {
	BaseDataset
}

var _ Dataset = &Layout{}

type LayoutArgs struct{}

type LayoutData struct{}

func (dset *Layout) Init(pipe *Pipeline) {
	dset.BaseDataset = BaseDataset{
		Pipeline: pipe,
		DsetName: "Layout",
		Dep:      "TrackParticles",
	}
}

func (dset *Layout) Configure(cfg *ConfigData) error {
	dset.FNames = [][]string{{path.Join(dset.Pipeline.Dir, "Layout.h5")}}
	return nil
}

func (dset *Layout) Read(fname string, args, data any) error {
	panic("NYI")
}

func (dset *Layout) Write(fname string, args, data any) error {
	panic("NYI")
}
