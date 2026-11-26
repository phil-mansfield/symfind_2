package candidates

import (
	"fmt"
)

type Candidate interface {
	// Creates a new instance of the same Candidate but initalialised according
	// to the given (Candidate-specific) config file. cores is a list of IDs
	// corresponding to the most-bound particles at infall.
	Init(cfg *Config, cores []int64) Candidate
	// Find returns a Result corresponding to a found halo corresponding to the
	// given
	Find(cfg *Config, part *Particles) *Result
	Name() string
}

var (
	Candidates = []Candidate{
		&CoreMean{},
		// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		&VariantA{},
		// AI-GENERATED-END
		// AI-GENERATED-BEGIN: v=1; task="implement shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		&VariantC{}, &VariantD{}, &VariantE{}, &VariantF{},
		// AI-GENERATED-END
		// AI-GENERATED-BEGIN: v=1; task="add spherical tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		&VariantCS{}, &VariantFS{},
		// AI-GENERATED-END
		// AI-GENERATED-BEGIN: v=1; task="benchmark tracking candidates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		&InputCenter{},
		// AI-GENERATED-END
		// AI-GENERATED-BEGIN: v=1; task="implement VariantB Rockstar unbinding"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		&VariantB{},
		// AI-GENERATED-END
		// AI-GENERATED-BEGIN: v=1; task="add iteration test candidate"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		&TestCandidate{},
		// AI-GENERATED-END
	}

	Instances = map[string]Candidate{}
)

// A simple configuration format.
type Config struct {
	Ints   map[string][]int64
	Floats map[string][]float64
	Bools  map[string][]bool
}

// Particles is a list of particles. All arrays must be the same length.
type Particles struct {
	// Position and velocity. These positions will not span the periodic
	// boundary and may not be within the range [0, L).
	X, V [][3]float32
	// Unique identifying ID
	ID []int64
	// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	// Smooth marks smoothly accreted particles. Inputs contain valid particles.
	Smooth []bool
	// AI-GENERATED-END
}

// Result is a summary of a single subhalo along with optional fields
// indicating particles that should be plotted in a special way.
type Result struct {
	// X and V are the position and velocity of the centre of the subhalo.
	X, V [3]float64

	// M and R50 are the bound mass and half-mass radius of subhalo.
	M, R50 float64

	// IsMerged is true if the candidate believes the subhalo is merged at the
	// given snapshot. Ok is false if the subhalo is merged, disrupted, or
	// temporarily lost and is true otherwise.
	IsMerged, Ok bool

	// Names and Particles are sets of particles that the method wants to
	// emphasise in the plots the test driver makes. The first set will be
	// plotted as red points, then orange, green, blue, and purple.
	Names     []string
	Particles []Particles
}

// InitCandidate creates a candidate with the identifying type name, name,
// and a unique integer ID for the halo branch. This is relevant for candidates
// that need to keep state from snapshot to snapshot. It is okay for the
// algorithms to assume that all the cores exist within the later-supplied
// particle sets. cores can be of any length, but in practice it will have
// a fixed but a priori unknown length in the vast majority of cases and will
// very rarely be smaller. cfg is a set of candidate-specific information need
// to calibrate the method.
func InitCandidate(name string, id int64, cfg *Config, cores []int64) {
	for i := range Candidates {
		if Candidates[i].Name() == name {
			key := fmt.Sprintf("%s:%d", name, id)
			if _, ok := Instances[key]; ok {
				panic(fmt.Sprintf("Created %s multiple times", key))
			} else {
				Instances[key] = Candidates[i].Init(cfg, cores)
				return
			}
		}
	}

	panic(fmt.Sprintf("Could not find candidate %s.", name))
}

// RunCandidate runs the candidate identified by name and id on the given
// particles. Config is a candidate-specific set of outside information which
// is needed on a snapshot-by-snapshot level by the candidate. It is separate
// from the initialisation configuration.
func RunCandidate(name string, id int64, cfg *Config, part *Particles) *Result {
	// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="confirmed"
	if part == nil || len(part.X) != len(part.V) ||
		len(part.X) != len(part.ID) || len(part.X) != len(part.Smooth) {
		panic("RunCandidate requires matching x, v, ID, and Smooth arrays")
	}
	// AI-GENERATED-END
	key := fmt.Sprintf("%s:%d", name, id)
	if c, ok := Instances[key]; ok {
		return c.Find(cfg, part)
	} else {
		panic(fmt.Sprintf("Could not find %s", key))
	}
}

// DeleteCandidate removes a candidate from internal storage.
func DeleteCandidate(name string, id int64) {
	key := fmt.Sprintf("%s:%d", name, id)
	if _, ok := Instances[key]; ok {
		delete(Instances, key)
	} else {
		panic(fmt.Sprintf("Could not find %s", key))
	}
}

// Returns true if the candidate is valid and false otherwise.
func ValidCandidate(name string) bool {
	for i := range Candidates {
		if Candidates[i].Name() == name {
			return true
		}
	}
	return false
}
