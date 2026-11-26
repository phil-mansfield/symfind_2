// package symlib implements a subset of the Python symlib library. All
// functions panic on error for now. The Go library uses a different RNG
// routine than Python and decompression may lead to different positions and
// velocities to within the compression routine's accuracy limit.
//
// All functions are thread-safe and not not allocate or cache global state.
package symlib

// Halo is a single halo. If Ok is false, all floating point fields are NaN and
// Flags is set to 0.
//
// Finder-dependent semantics:
// Symfind-1:
// - M corresponds to the SYMFIND_DTYPE's "m_raw" field
// - HaloFlagIsErr corresponds to  SYMFIND_DTYPE's "is_err" field
// - HaloFlagInterp corresponds to SYMFIND_DTYPE's "interp" field
// Rockstar:
//   - M corresponds to the "m" field of ROCKSATR_DTYPE
//   - R50 corresponds to CORE_DTYPE's r50_bound_rs and is NaN if no
//     corresponding Symfind-1 catalogue exists or if the corresponding
//     SYMFIND_DTYPE value has "ok" == False or if Flags & HaloFlagIsErr != 0.
//   - HaloFlagIsErr corresponds to CORE_DTYPES's is_err_rs and is 0 if no
//     corresponding Symfind-1 catalogue exists of if the corresponding
//     SYMFIND_DTYPE value has "ok" == False.
//   - Flags & HaloFlagInterp is always 0.
type Halo struct {
	// X is the position in pkpc relative to the host centre.
	X [3]float64
	// V is the velocity in km/s relative to the host velocity.
	V [3]float64
	// R50 is the 3d half-mass radius in pkpc.
	R50 float64
	// M is the bound mass in Msun.
	M float64
	// Flags contains various binary flags indicating uncommonly used
	// information about the halo.
	Flags uint64
	// Ok is true if the halo is valid at this snapshot and false otherwise.
	Ok bool
}

const (
	HaloFlagInterp uint64 = 1 << iota
	HaloFlagIsErr
	// ... more as needed
)

type History struct {
	Mpeak, MpeakPre, Vpeak float64

	DisruptSnap     int
	InfallSnap      int     // Old name: first_infall_snap
	HostInfallSnap  int     // Old name: merger_snap
	HostInfallRatio float64 // Old name: merger_ratio

	BranchIndex, Start, End int

	Flags uint64
}

// HistoryFlag is a binary value associated with the a halo and can be checked
// for with with history.Flags & HistoryFlagXYZ != 0.
type HistoryFlag uint64

const (
	HistoryFlagIsReal uint64 = 1 << iota
	HistoryFlagIsDisappear
	HistoryFlagIsMainSub
	HistoryFlagFalseSelection
)

// ReadHaloes is equivalent to symlib.read_rockstar and symlib.read_symfind.
// It reads the haloes associated with the directory dir for a
// given halo finder. The first output is a 2d array of halo properties for a
// given host with dimension N_halo by N_snapshot. The second output is a list
// of summary information about each branch.
//
// Accepted halo finder names: "RCT" (read_rockstar) and "Symfind-1"
// (read_symfind). Symfind-1 follows the same convention as Python, trying to
// find the "fid4" suffix first and the "fid3" suffix next. Failure to find
// either leads to a panic.
func ReadHaloes(dir, finder string) ([][]Halo, []History) {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return loadHaloes(dir, finder)
	// AI-GENERATED-END
}

type Particles struct {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	data *particleData
	// AI-GENERATED-END
}

// NewParticles returns a Particles instance, which contains the
// same general header information as a symlib.Particles instance. dir is the
// target simulation directory.
//
// In symlib, certain fields can be included with the include=[...] argument.
// In this version, "E" is always included if the corresponding files exist.
func NewParticles(dir string) *Particles {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return &Particles{data: loadParticles(dir)}
	// AI-GENERATED-END
}

type Part struct {
	// Unlike in symlib, Ok, Flag, and ID are stored within the Flags1 and
	// Flags2 fields. These fields are not transparent to the user and must be
	// accessed and set via the Ok, Smooth, and ID methods and their respective
	// setter methods.
	Flags1, Flags2 uint32
	// X and V are the positions and velocities of the particle in pkpc and
	// km/s relative to the host centre.
	X, V [3]float32
	// E is the tree-code-determined energy of the particle, equivalent to
	// the energy read by symlib.Particles with include=["E"]. E is NaN if no
	// corresponding file exists.
	E float32
}

const (
	PartFlagOk uint32 = 1 << (31 - iota)
	PartFlagSmooth
	PartFlagID = ^(PartFlagOk | PartFlagSmooth)
)

// Ok returns true if the particle is valid at the current snapshot and false
// otherwise.
func (p *Part) Ok() bool { return p.Flags1&PartFlagOk != 0 }

// Smooth returns true if a particle was smoothly accreted to the current halo
// and false otherwise
func (p *Part) Smooth() bool { return p.Flags1&PartFlagSmooth != 0 }

// ID returns the unique ID of the paritcle. Due to space constraints, only
// IDs less than 2^62 can be used and is assumed that IDs this large are not
// supplied to the library.
func (p *Part) ID() uint64 {
	return (uint64(p.Flags1&PartFlagID) << 32) | uint64(p.Flags2)
}

func (p *Part) SetOk(ok bool) {
	if ok {
		p.Flags1 |= PartFlagOk
	} else {
		p.Flags1 &= ^PartFlagOk
	}
}
func (p *Part) SetSmooth(smooth bool) {
	if smooth {
		p.Flags1 |= PartFlagSmooth
	} else {
		p.Flags1 &= ^PartFlagSmooth
	}
}

func (p *Part) SetID(id uint64) {
	p.Flags2 = uint32(id)
	p.Flags1 &= ^PartFlagID
	p.Flags1 |= PartFlagID & uint32(id>>32)
}

// Read is equivalent to symlib.Particles.read(). snap is the target snapshot,
// halo is the index of the halo within the output of ReadHaloes (or -1 for
// all haloes.), and mode is "current", "all", or "smooth"/"stars", with the
// same semantics as in symlib. One []Part array is returned for each halo,
// although all arrays other than halo will be nil if halo != -1. Particles are
// always returned as if the Python flag comoving=False. If a halo has zero
// particles, its array will be length-zero, not nil.
//
// Previous return results can be re-used as a buffer. The outermost array is
// resized and all the returned []Part arrays are slices of the same contiguous
// array with the first non-nil array corresponding to the start of the
// underlying array. If a buffer is passed, Read will assume this is true and
// reasize the first non-nil element to hold the output. If no non-nil slices
// are contained in buf, a new backing array for the inner slices is allocated.
//
// Random numbers used during decompression are seeded by the same value at the
// start of all reads. Any analysis which relied on values more accurate than
// Accuracy is inherently invalid.
func (part *Particles) Read(snap, halo int, mode string, buf ...[][]Part) [][]Part {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return part.data.read(snap, halo, mode, buf)
	// AI-GENERATED-END
}

// CoreIndices is the rough equivalent of symlib.Particles.core_indices. This
// returns the indices of the core particles within the output of
// Particles.Read. snap is the snapshot, halo is either the index of the target
// halo or -1 to indicate all haloes, and mode is the mode of the array that
// the returned indices target. If only one halo is targeted, all other
// elements of the output are nil. snap == -1 is accepted for "all" and "smooth"
// modes.
//
// Core particles maintain the same location as in the underlying core particle
// file across snapshots and read modes. Core particles that are currently
// invalid due to the mode or particles which were initially missed due to rare
// errors caused by core-identification not finding enough particles are set to
// -1. This is the same as the Python library's behaviour. "smooth" and "all"
// modes ignore the snap argument.
//
// Buffer semantics are handled identically to Read. The host returns nil.
func (part *Particles) CoreIndices(snap, halo int, mode string, buf ...[][]int) [][]int {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return part.data.cores(snap, halo, mode, buf)
	// AI-GENERATED-END
}

// Count returns the number of particles which would be read in by Read. snap,
// halo, and mode have the same meaning as in Read. The returned array has
// one element for each halo. If halo != -1 the elements other than the
// specified one are set to -1. snap == -1 is accepted for "all" and "smooth"
// modes.
func (part *Particles) Count(snap, halo int, mode string, buf ...[]int) []int {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	p := part.data
	if mode != "current" {
		snap = 0
	}
	validateSelection(snap, halo, len(p.scale), len(p.keep), mode)
	counts := p.counts(snap, halo, mode)
	out := resize(buf, len(counts))
	copy(out, counts)
	return out
	// AI-GENERATED-END
}

// Accuracy returns the quantisation size used for positions and velocities in
// each dimension for the smoothly accreted particle component. snap and halo
// have the same meaning as in Read and the returned array has one element for
// each halo. If halo != -1, the elements other than the specified one are set
// to NaN.
//
// mode must be set to "x" or "v" for positions and velocities in units of pkpc
// and km/s, repsectively. If the halo is empty and has not quantisation,
// NaNs are returned.
func (part *Particles) Accuracy(snap, halo int, mode string, buf ...[][3]float32) [][3]float32 {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return part.data.accuracy(snap, halo, mode, buf)
	// AI-GENERATED-END
}
