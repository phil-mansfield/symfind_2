package pipeline

var Symfind2 = &Pipeline{
	Stages: []Stage{
		&BuildInfo{},
		&Configure{},
		&Data{},
		&AnnotateTree{},
		&TrackParticles{},
		// FindCores
		// FindSubhaloes
		// PostProcess (needed?)
	},

	Datasets: []Dataset{
		&Config{},
		&InputTree{},
		&Tree{},
		&InputParticles{},
		&Layout{},
	},
}
