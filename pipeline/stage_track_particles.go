package pipeline

// AI-GENERATED-BEGIN: v=1; task="particle-skeleton-completion-notes"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
// Remaining work:
// - Define stage arguments and snapshot-to-ID mapping.
// - Load the required tree and particle data.
// - Implement particle tracking and layout output.
// - Implement check mode and error reporting.
// - Update help text and validate the stage on a small simulation.
// AI-GENERATED-END

type TrackParticles struct {
	BaseStage
	Pipe *Pipeline
}

var _ Stage = &TrackParticles{}

func (stage *TrackParticles) Init(pipe *Pipeline) {
	stage.Pipe = pipe
	stage.StageName = "TrackParticles"
	stage.StageDependencies = []string{"Config", "Tree", "InputParticles"}
}

func (stage *TrackParticles) NumIDs() int {
	return 1
}

func (stage *TrackParticles) Run(id int, check bool, args map[string]string) error {
	panic("NYI")
}

func (stage *TrackParticles) Help() string {
	return `Stage: track_particles

    track_particles tracks simulation particles and produces Layout.h5.
    This stage is not yet implemented.`
}
