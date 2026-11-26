package candidates

import (
	"fmt"
	"math"
	"slices"

	"github.com/phil-mansfield/chimera/vec"
	"github.com/phil-mansfield/gravitree"
)

// GCosmo is G in kpc (km/s)^2 per solar mass
const GCosmo = 4.3009172706e-6

type Float interface {
	~float32 | ~float64
}

// phiCirc returns the specific potential on the surface of a sphere with
// mass m and radius r.
func phiCirc[F Float](m, r F) F {
	return -GCosmo * m / r
}

// SphericalPotential returns the spherically averaged specific potential
// relative to x0. x and x0 are in pkpc. Results have units of (km/s)^2, and
// are non-positive.
//
// Required parameters are "mp" (particle mass in Msun), "eps" (softening
// scale in ckpc), and "a" (scale factor). Radii are softened as
// sqrt(r^2 + (eps*a)^2).
//
// If supplied, ok[0] must have length len(x). Only true entries contribute
// mass and receive a computed potential; false entries receive zero.
func SphericalPotential[F Float](param map[string]float64, x [][3]F, x0 [3]F, ok ...[]bool) []F {
	// Extract parameters
	mp := param["mp"]
	eps := param["eps"] * param["a"]

	// Mask particles if mas is supplied
	if len(ok) > 0 {
		if len(ok[0]) != len(x) {
			panic(fmt.Sprintf("Mask of length %d supplied to SphericalPotential, but length of x is %d.", len(ok[0]), len(x)))
		}
		x = vec.Mask(x, ok[0])
		if len(x) == 0 {
			return make([]F, len(ok[0]))
		}
	}

	// Sort by radius
	r := CalcR(x, x0)
	order := vec.Argsort(r)
	r = vec.At(r, order)

	// Compute phi. Phi is the sum of the phi from enclosed mass (including
	// the particle) evaluated at the particle's radius. plus the potential of
	// each shell of outer mass evlauated at the location of the shell.
	phi := make([]F, len(x))
	outerTerm := 0.0
	for i := len(phi) - 1; i >= 0; i-- {
		rr := float64(r[i])
		rr = math.Sqrt(rr*rr + eps*eps) // soften
		innerTerm := phiCirc(float64(i+1)*mp, rr)
		phi[i] = F(innerTerm + outerTerm)
		outerTerm += phiCirc(mp, rr)
	}

	// Invert sorting and masking.
	phi = vec.UndoAt(phi, order)
	if len(ok) > 0 {
		phi = vec.UndoMask(phi, ok[0])
	}

	return phi
}

// CalcR computes |x - x0|
func CalcR[F Float](x [][3]F, x0 [3]F) []F {
	r := make([]F, len(x))

	for i := range r {
		r2 := 0.0
		for dim := range 3 {
			dx := float64(x[i][dim]) - float64(x0[dim])
			r2 += dx * dx
		}
		r[i] = F(math.Sqrt(r2))
	}

	return r
}

// AI-GENERATED-BEGIN: v=1; task="select potential evaluation method"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
type PotentialMethodFlag int

const (
	Spherical PotentialMethodFlag = iota
	Tree
)

// AI-GENERATED-END

// EnergyOptions is a set of optional arguments to IterativeUnbinding and
// CenterOfMass.
type EnergyOptions struct {
	// Spherical is the default and includes each particle's own shell.
	// Tree uses gravitree with Plummer softening and excludes self pairs.
	PotentialMethod PotentialMethodFlag
	TreeOptions     *gravitree.TreeOptions

	UpdateMethod UpdateMethodFlag // How x0 and v0 are updated

	Loops int // 0 indicates to loop until convergence

	// Controls how the core is calculated. Larger number is used.
	CoreCount    int     //  The core particles are the CoreCount most-bound particles
	CoreFraction float64 // The core particles are the N*CoreFraction most-bound particles
	// CenterMask selects a fixed set of input particles for UpdateByMask.
	// Only particles still bound in the current iteration enter the means.
	CenterMask []bool

	// ComputeIterativeStats causes IterativeUnbinding to compute statistics
	// about the number of iteration performed. This flag is ignored for
	// functions other than IterativeUnbinding.
	ComputeIterativeStats bool
	// IterativeStats must be non-nil when ComputeIterativeStats is true.
	// Its Fraction slice is reset and filled by each call. When statistics
	// are disabled, the pointer and its contents are left unchanged.
	IterativeStats *IterativeStats
}

type IterativeStats struct {
	// Fraction has one element for each iteration of IterativeUnbinding. Each
	// element is equal to the m_i/m_0, the fraction of the intial particles
	// which are still bound at this iteration.
	// The terminating iteration is included. Empty input records zero.
	Fraction []float64
}

// AI-GENERATED-BEGIN: v=1; task="select potential evaluation method"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"

// EnergyPotential returns specific potentials in (km/s)^2. Only masked
// particles contribute mass and receive a potential. The tree method uses
// pair separations rather than radii about x0.
func EnergyPotential[F Float](param map[string]float64, x [][3]F, x0 [3]F, ok []bool, opt EnergyOptions) []F {
	switch opt.PotentialMethod {
	case Spherical:
		return SphericalPotential(param, x, x0, ok)
	case Tree:
		// Evaluate below.
	default:
		panic("Unknown PotentialMethod")
	}

	if len(ok) != len(x) {
		panic(fmt.Sprintf("Mask of length %d supplied to EnergyPotential, but length of x is %d.", len(ok), len(x)))
	}

	points := make([][3]float64, 0, len(x))
	for i := range x {
		if ok[i] {
			points = append(points, [3]float64{
				float64(x[i][0]), float64(x[i][1]), float64(x[i][2]),
			})
		}
	}
	phi := make([]F, len(x))
	if len(points) == 0 {
		return phi
	}

	var treeOpt gravitree.TreeOptions
	if opt.TreeOptions != nil {
		treeOpt = *opt.TreeOptions
	}
	tree := gravitree.NewTree(points, treeOpt)
	potential := make(gravitree.Potential, len(points))
	tree.Evaluate(param["eps"]*param["a"], potential)

	j := 0
	for i := range phi {
		if ok[i] {
			phi[i] = F(GCosmo * param["mp"] * potential[j])
			j++
		}
	}
	return phi
}

// AI-GENERATED-END

// AI-GENERATED-BEGIN: v=1; task="evaluate remnant potential at removed particles"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"

// EnergyPotentialAt evaluates the specific potential of source particles x
// at massless targets y in (km/s)^2. Coordinates are in pkpc. Parameters and
// softening match EnergyPotential. Spherical shells are centred on x0.
// Targets contribute no mass; no self-pair subtraction is performed. Use
// EnergyPotential for source particles and this function for removed ones.
func EnergyPotentialAt[F Float](param map[string]float64, x, y [][3]F, x0 [3]F, opt EnergyOptions) []F {
	phi := make([]F, len(y))
	if opt.PotentialMethod != Spherical && opt.PotentialMethod != Tree {
		panic("Unknown PotentialMethod")
	}
	if len(x) == 0 || len(y) == 0 {
		return phi
	}
	mp, eps := param["mp"], param["eps"]*param["a"]
	if opt.PotentialMethod == Tree {
		points := make([][3]float64, len(x))
		targets := make([][3]float64, len(y))
		for i := range x {
			for d := range 3 {
				points[i][d] = float64(x[i][d])
			}
		}
		for i := range y {
			for d := range 3 {
				targets[i][d] = float64(y[i][d])
			}
		}
		var treeOpt gravitree.TreeOptions
		if opt.TreeOptions != nil {
			treeOpt = *opt.TreeOptions
		}
		tree := gravitree.NewTree(points, treeOpt)
		target := gravitree.NewArrayTree(targets)
		potential := make(gravitree.Potential, len(y))
		tree.EvaluateAt(&target.Tree, eps, potential)
		for i := range phi {
			phi[i] = F(GCosmo * mp * potential[i])
		}
		return phi
	}

	// Interior shells act at the target radius; exterior shells act at
	// their own radii, with the same radial softening as SphericalPotential.
	r := CalcR(x, x0)
	slices.Sort(r)
	outer := make([]float64, len(r)+1)
	for i := len(r) - 1; i >= 0; i-- {
		rr := float64(r[i])
		outer[i] = outer[i+1] + phiCirc(mp, math.Sqrt(rr*rr+eps*eps))
	}
	for i, rr := range CalcR(y, x0) {
		n, _ := slices.BinarySearch(r, rr)
		// Equal-radius shells give the same contribution on either side.
		inner := 0.0
		if n > 0 {
			radius := float64(rr)
			inner = phiCirc(float64(n)*mp, math.Sqrt(radius*radius+eps*eps))
		}
		phi[i] = F(inner + outer[n])
	}
	return phi
}

// AI-GENERATED-END

// UpdateMethodFlag indicates how updates in halo position/velocity are handled
// during iterativ eunbinding.
type UpdateMethodFlag int

const (
	// Never update halo phase space position from the initial guess.
	InputOnly UpdateMethodFlag = iota
	// The guess for the halo phase space position is the mean of the
	// particles in the previous iteration.
	UpdateByMean
	// The guess for the halo phase space position is the mean of some subset
	// of the most-bound particles from the previous iteration.
	UpdateByCore
	// AI-GENERATED-BEGIN: v=1; task="share fixed-particle center updates"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	UpdateByMask
	// AI-GENERATED-END
)

func CenterOfMass[F Float](x [][3]F, E []F, opt ...EnergyOptions) [3]F {
	if len(opt) == 0 {
		opt = []EnergyOptions{{}}
	}

	var sum [3]float64

	switch opt[0].UpdateMethod {
	case InputOnly, UpdateByMean:
		// Just take the mean of the particle
		for i := range x {
			for dim := range sum {
				sum[dim] += float64(x[i][dim])
			}
		}

		for dim := range sum {
			sum[dim] /= float64(len(x))
		}
	case UpdateByCore:
		order := vec.Argsort(E)

		n := int(float64(len(E)) * opt[0].CoreFraction)
		n = max(opt[0].CoreCount, n)
		n = min(n, len(E))

		if n == 0 {
			panic("UpdateByCore selected, but 0 particles specified by Core options.")
		}

		for i := range n {
			for dim := range sum {
				sum[dim] += float64(x[order[i]][dim])
			}
		}

		for dim := range sum {
			sum[dim] /= float64(n)
		}
	default:
		panic("Unknown UpdateMethod")
	}

	out := [3]F{}
	for i := range out {
		out[i] = F(sum[i])
	}
	return out
}

// IterativeUnbinding returns specific energies and final position and velocity.
// Energies are from the last unbinding iteration, in (km/s)^2. Removed
// particles have +Inf energy; negative energies identify bound particles.
// Removed particles stay excluded. Loops == 0 iterates until the mask and
// center stop changing. If Loops > 0, iterations are performed until
// convergence or until that many loops have been performed, whichever occurs
// first. At the loop limit, returned centres may include an update after the
// last energy evaluation.
func IterativeUnbinding[F Float](param map[string]float64, x, v [][3]F, x0, v0 [3]F, opt ...EnergyOptions) ([]F, [3]F, [3]F) {
	if len(opt) == 0 {
		opt = []EnergyOptions{{}}
	}
	// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	if len(x) != len(v) || opt[0].Loops < 0 {
		panic("IterativeUnbinding requires matching x/v lengths and nonnegative Loops")
	}
	// AI-GENERATED-END

	// AI-GENERATED-BEGIN: v=1; task="record iterative bound fractions"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	if opt[0].ComputeIterativeStats {
		if opt[0].IterativeStats == nil {
			panic("ComputeIterativeStats requires a non-nil IterativeStats pointer")
		}
		opt[0].IterativeStats.Fraction = opt[0].IterativeStats.Fraction[:0]
	}
	// AI-GENERATED-END

	// Set up masks
	n := len(x)
	// AI-GENERATED-BEGIN: v=1; task="share fixed-particle center updates"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	if opt[0].UpdateMethod == UpdateByMask && len(opt[0].CenterMask) != n {
		panic("UpdateByMask requires one CenterMask entry per particle")
	}
	// AI-GENERATED-END
	ok := make([]bool, n)
	for i := range ok {
		ok[i] = true
	}

	nPrev := n
	var E []F
	for i := 0; i < opt[0].Loops || opt[0].Loops == 0; i++ {
		E = EnergyPotential(param, x, x0, ok, opt[0])
		UToE(E, v, v0)

		// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
		nCurr := 0
		for i := range ok {
			ok[i] = ok[i] && E[i] < 0
			if !ok[i] {
				E[i] = F(math.Inf(1))
			}
			if ok[i] {
				nCurr++
			}
		}
		// AI-GENERATED-END

		// AI-GENERATED-BEGIN: v=1; task="record iterative bound fractions"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
		if opt[0].ComputeIterativeStats {
			fraction := 0.0
			if n > 0 {
				fraction = float64(nCurr) / float64(n)
			}
			stats := opt[0].IterativeStats
			stats.Fraction = append(stats.Fraction, fraction)
		}
		// AI-GENERATED-END

		if nCurr == 0 {
			return E, x0, v0
		}
		prevX, prevV := x0, v0

		switch opt[0].UpdateMethod {
		case InputOnly: // no-op, keep old x0, v0
		case UpdateByMean, UpdateByCore:
			x0 = CenterOfMass(vec.Mask(x, ok), vec.Mask(E, ok), opt[0])
			v0 = CenterOfMass(vec.Mask(v, ok), vec.Mask(E, ok), opt[0])

		// AI-GENERATED-BEGIN: v=1; task="share fixed-particle center updates"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
		case UpdateByMask:
			selected := make([]bool, n)
			nSelected := 0
			for j := range selected {
				selected[j] = ok[j] && opt[0].CenterMask[j]
				if selected[j] {
					nSelected++
				}
			}
			// The caller can restart with its fallback if all tracers escape.
			if nSelected == 0 {
				return E, x0, v0
			}
			mean := EnergyOptions{UpdateMethod: UpdateByMean}
			x0 = CenterOfMass(vec.Mask(x, selected), nil, mean)
			v0 = CenterOfMass(vec.Mask(v, selected), nil, mean)
		// AI-GENERATED-END
		default:
			panic("Unknown UpdateMethod")
		}
		// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
		if nCurr == nPrev && x0 == prevX && v0 == prevV {
			return E, x0, v0
		}
		nPrev = nCurr
		// AI-GENERATED-END
	}
	// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	return E, x0, v0
	// AI-GENERATED-END
}

// UToE converts an array of potential energies to total energies. U is in
// units of (km/s)^2, and v and v0 are in units of km/s.
func UToE[F Float](U []F, v [][3]F, v0 [3]F) {
	for i := range U {
		v2 := 0.0
		for dim := range v0 {
			dv := float64(v[i][dim]) - float64(v0[dim])
			v2 += dv * dv
		}
		U[i] += F(v2 / 2)
	}
}

// RadialProfile is the number of particles in logarithmically-spaced
// bins.
type RadialProfile struct {
	// X0 and V0 are the position and velocity of the centre of the profile in
	// pkcp and km/s, respecitvely.
	X0, V0 [3]float64
	// LogRMin is log10 of the minimum radius of the profile in pkpc.
	LogRMin float64
	// DLogR is the width of the bins in dex.
	DLogR float64
	// Nenc the is number of particles between 10^{LogRMin + i*DLogR}
	// and 10^{LogRMin + (i+1)*DLogR}. N, V2Mean, and V2Var must all have
	// the same length.
	N []uint32
	// V2Mean and V2Var are the mean and sample varaince of |v_i -v0|^2 in each
	// radial bin in units of (km/s)^2 and (km/2)^4, respecitvely. These values
	// are NaN if no points are in the bin and V2Var is NaN if one value is in
	// the bin.
	V2Mean, V2Var []float32
	// NInner is the number of particles contained within LogRMin.
	NInner uint32
}

// RadialProfilePhiBuffer stores state needed to compute Phi for a
// RadialProfile. Its contents may be resized between calls to Phi.
//
// In all funcitons that take a RadialProfileBuffer argument, Resize must be
// used to resize the buffers to ensure uniform behaviour.
// A nil buffer is accepted by every function and allocates scratch as needed.
type RadialProfileBuffer struct {
	// Integer buffers. Meanings can change between different functions and
	// must be specified in a comment at the start of functions which use it.
	Ints [][]int64
	// Floating point buffers. Meanings can change between different functions
	// and must be specified in a comment at the start of functions which use
	// it.
	Floats [][]float64
}

// Resize resizes the RadialProfileBuffer buffers so that Ints and Floats have
// the same lengths as intSizes and floatSizes, respectively, with intenral
// sizes being given by the corresponding elements of intSizes and FloatSizes.
// Buffers are zeroed before returning.
//
// A nil pointer is a valid reciever and leads to new allocations rather than
// resizes. Otherwise the same RadialProfileBuffer is returned.
func (pbuf *RadialProfileBuffer) Resize(intSizes, floatSizes []int) *RadialProfileBuffer {
	// AI-GENERATED-BEGIN: v=1; task="plan radial profile implementation"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	// Implementation plan:
	// - Allocate a RadialProfileBuffer if the receiver is nil.
	// - Reject negative requested sizes before modifying the buffers.
	// - Grow and reslice the outer slices, then each requested inner slice,
	//   reusing capacity with slices.Grow. Clear every active inner slice,
	//   including reused elements, so all requested buffers contain zeros.
	// - Return len(intSizes) integer buffers and len(floatSizes) float
	//   buffers, with lengths specified by the corresponding size entries.
	// - Return the resulting buffer pointer, including for a nil receiver.
	// AI-GENERATED-END
	// AI-GENERATED-BEGIN: v=1; task="implement radial profile contracts"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	for _, sizes := range [][]int{intSizes, floatSizes} {
		for _, size := range sizes {
			if size < 0 {
				panic("RadialProfileBuffer.Resize requires nonnegative sizes")
			}
		}
	}
	if pbuf == nil {
		pbuf = &RadialProfileBuffer{}
	}

	pbuf.Ints = slices.Grow(pbuf.Ints,
		max(0, len(intSizes)-len(pbuf.Ints)))[:len(intSizes)]
	pbuf.Floats = slices.Grow(pbuf.Floats,
		max(0, len(floatSizes)-len(pbuf.Floats)))[:len(floatSizes)]
	for i, size := range intSizes {
		buf := pbuf.Ints[i]
		pbuf.Ints[i] = slices.Grow(buf, max(0, size-len(buf)))[:size]
		clear(pbuf.Ints[i])
	}
	for i, size := range floatSizes {
		buf := pbuf.Floats[i]
		pbuf.Floats[i] = slices.Grow(buf, max(0, size-len(buf)))[:size]
		clear(pbuf.Floats[i])
	}
	return pbuf
	// AI-GENERATED-END
}

// NewRadialProfile allocates a new RadialProfile. rMin and Max must be finite,
// positive values with rMin < rMax. n mus tbe positive.
func NewRadialProfile(x0, v0 [3]float64, rMin, rMax float64, n int) *RadialProfile {
	prof := &RadialProfile{}
	prof.Reset(x0, v0, rMin, rMax, n)
	return prof
}

// Reset is equivalent to NewRadialProfile, except internal buffers are resized
// from an existing profile instead of being allocated anew.
func (prof *RadialProfile) Reset(x0, v0 [3]float64, rMin, rMax float64, n int) {
	// AI-GENERATED-BEGIN: v=1; task="plan radial profile implementation"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	// Implementation plan:
	// - Validate finite, positive rMin < rMax and positive n before mutation.
	// - Set X0, V0, LogRMin = log10(rMin), and
	//   DLogR = (log10(rMax) - LogRMin)/float64(n).
	// - Grow and reslice N, V2Mean, and V2Var to n, reusing capacity.
	// - Clear N and NInner; fill both moment slices with NaN.
	// AI-GENERATED-END
	// AI-GENERATED-BEGIN: v=1; task="implement radial profile contracts"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	if !(0 < rMin && rMin < rMax) || math.IsInf(rMax, 0) || n <= 0 {
		panic("RadialProfile.Reset requires finite 0 < rMin < rMax and n > 0")
	}

	prof.X0, prof.V0 = x0, v0
	prof.LogRMin = math.Log10(rMin)
	prof.DLogR = (math.Log10(rMax) - prof.LogRMin) / float64(n)
	prof.N = slices.Grow(prof.N, max(0, n-len(prof.N)))[:n]
	prof.V2Mean = slices.Grow(prof.V2Mean,
		max(0, n-len(prof.V2Mean)))[:n]
	prof.V2Var = slices.Grow(prof.V2Var,
		max(0, n-len(prof.V2Var)))[:n]
	clear(prof.N)
	prof.NInner = 0
	for i := range prof.N {
		prof.V2Mean[i], prof.V2Var[i] = float32(math.NaN()), float32(math.NaN())
	}
	// AI-GENERATED-END
}

// Insert inserts points into bins according to (r_i, r_{i+1}]. Repeated Insert
// calls accumulated counts and velocity moments. Points > rMax are ignored and
// all particles <= rMin are added to NInner. len(x) must equal len(v).
func (prof *RadialProfile) Insert(x, v [][3]float32, pbuf *RadialProfileBuffer) {
	// AI-GENERATED-BEGIN: v=1; task="plan radial profile implementation"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	// Implementation plan:
	// - Require matching input lengths. Set pbuf = pbuf.Resize(...) so a
	//   nil input allocates workspace. For n bins, request 1 integer buffer
	//   and 2 float buffers: intSizes = [n+1], floatSizes = [n, n].
	//   Ints[0] holds n bin counts plus NInner; Floats[0] holds n means;
	//   Floats[1] holds n centered sums of squares (M2).
	// - Initialize scratch from the profile. Use M2 = (N-1)*V2Var for
	//   N >= 2; initialize empty and singleton M2 to zero without using NaN.
	// - Compute radii and squared relative speeds in float64 after converting
	//   coordinates, before subtracting X0 and V0.
	// - Ignore NaN radii and radii above rMax; count radii <= rMin
	//   in the inner count.
	//   Locate other bins from log radius, checking adjacent physical edges
	//   so exact edges follow the documented (r_i, r_{i+1}] convention.
	// - Update each selected bin's count, mean, and M2 using Welford's
	//   algorithm in scratch, retaining float64 precision across the call.
	// - Check counts fit uint32 before committing. Store sample variance
	//   M2/(N-1), with the documented NaNs for empty and singleton bins.
	// AI-GENERATED-END
	// AI-GENERATED-BEGIN: v=1; task="implement radial profile contracts"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	if len(x) != len(v) {
		panic("RadialProfile.Insert requires matching x/v lengths")
	}
	n := len(prof.N)
	pbuf = pbuf.Resize([]int{n + 1}, []int{n, n})
	counts, means, m2 := pbuf.Ints[0], pbuf.Floats[0], pbuf.Floats[1]
	counts[n] = int64(prof.NInner)
	for i, count := range prof.N {
		counts[i] = int64(count)
		if count > 0 {
			means[i] = float64(prof.V2Mean[i])
		}
		if count > 1 {
			m2[i] = float64(count-1) * float64(prof.V2Var[i])
		}
	}

	rMin := math.Pow(10, prof.LogRMin)
	rMax := math.Pow(10, prof.LogRMin+float64(n)*prof.DLogR)
	for i := range x {
		r2, v2 := 0.0, 0.0
		for dim := range 3 {
			dx := float64(x[i][dim]) - prof.X0[dim]
			dv := float64(v[i][dim]) - prof.V0[dim]
			r2 += dx * dx
			v2 += dv * dv
		}
		r := math.Sqrt(r2)
		if math.IsNaN(r) || r > rMax {
			continue
		}
		if r <= rMin {
			counts[n]++
			continue
		}

		bin := prof.binIndex(r)
		counts[bin]++
		delta := v2 - means[bin]
		means[bin] += delta / float64(counts[bin])
		m2[bin] += delta * (v2 - means[bin])
	}

	for _, count := range counts {
		if count > math.MaxUint32 {
			panic("RadialProfile.Insert particle count exceeds uint32")
		}
	}
	prof.NInner = uint32(counts[n])
	for i := range prof.N {
		prof.N[i] = uint32(counts[i])
		prof.V2Mean[i], prof.V2Var[i] = float32(math.NaN()), float32(math.NaN())
		if counts[i] > 0 {
			prof.V2Mean[i] = float32(means[i])
		}
		if counts[i] > 1 {
			prof.V2Var[i] = float32(m2[i] / float64(counts[i]-1))
		}
	}
	// AI-GENERATED-END
}

// Merge merges two RadialProfiles into prof1. Counts are added together and
// velocity moments are updated. If the two profiles do not have exactly the
// same X0, V0, LogRMin, DLogR, and array lengths, the  method panics. prof2
// remains unchanged.
func (prof1 *RadialProfile) Merge(prof2 *RadialProfile, pbuf *RadialProfileBuffer) {
	// AI-GENERATED-BEGIN: v=1; task="plan radial profile implementation"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	// Implementation plan:
	// - Require matching centers, radial grids, and lengths,
	//   including equal lengths for all three arrays within each profile.
	// - Set pbuf = pbuf.Resize(...) so a nil input allocates workspace.
	//   For n bins, request 1 integer buffer and 2 float buffers:
	//   intSizes = [n+1], floatSizes = [n, n].
	//   Ints[0] holds merged counts plus NInner;
	//   Floats[0] and Floats[1] hold merged means and sample variances.
	// - Add counts, including NInner, checking that results fit uint32.
	// - Skip empty contributions and copy moments from a sole nonempty bin.
	//   Otherwise convert sample variances to M2, treating singleton M2 as
	//   zero. With delta = mean2-mean1 and count = count1+count2, combine:
	//   mean = mean1 + delta*count2/count;
	//   M2 = M2_1 + M2_2 + delta*delta*count1*count2/count.
	// - Compute in float64, converting counts before multiplication. Store
	//   M2/(count-1), preserving empty and singleton NaN conventions.
	// - Commit scratch results to prof1 after validation; do not write prof2.
	// AI-GENERATED-END
	// AI-GENERATED-BEGIN: v=1; task="implement radial profile contracts"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	n := len(prof1.N)
	if prof1.X0 != prof2.X0 || prof1.V0 != prof2.V0 ||
		prof1.LogRMin != prof2.LogRMin || prof1.DLogR != prof2.DLogR ||
		len(prof2.N) != n || len(prof1.V2Mean) != n ||
		len(prof1.V2Var) != n || len(prof2.V2Mean) != n ||
		len(prof2.V2Var) != n {
		panic("RadialProfile.Merge requires matching centers, grids, and lengths")
	}

	pbuf = pbuf.Resize([]int{n + 1}, []int{n, n})
	counts, means, variances := pbuf.Ints[0], pbuf.Floats[0], pbuf.Floats[1]
	counts[n] = int64(prof1.NInner) + int64(prof2.NInner)
	for i := range prof1.N {
		counts[i] = int64(prof1.N[i]) + int64(prof2.N[i])
	}
	for _, count := range counts {
		if count > math.MaxUint32 {
			panic("RadialProfile.Merge particle count exceeds uint32")
		}
	}

	for i := range prof1.N {
		n1, n2 := float64(prof1.N[i]), float64(prof2.N[i])
		means[i], variances[i] = math.NaN(), math.NaN()
		switch {
		case n1 == 0:
			means[i], variances[i] = float64(prof2.V2Mean[i]), float64(prof2.V2Var[i])
		case n2 == 0:
			means[i], variances[i] = float64(prof1.V2Mean[i]), float64(prof1.V2Var[i])
		default:
			mean1, mean2 := float64(prof1.V2Mean[i]), float64(prof2.V2Mean[i])
			delta, count := mean2-mean1, n1+n2
			m2 := delta * delta * n1 * n2 / count
			if n1 > 1 {
				m2 += (n1 - 1) * float64(prof1.V2Var[i])
			}
			if n2 > 1 {
				m2 += (n2 - 1) * float64(prof2.V2Var[i])
			}
			means[i] = mean1 + delta*n2/count
			variances[i] = m2 / (count - 1)
		}
	}

	prof1.NInner = uint32(counts[n])
	for i := range prof1.N {
		prof1.N[i] = uint32(counts[i])
		prof1.V2Mean[i], prof1.V2Var[i] = float32(means[i]), float32(variances[i])
	}
	// AI-GENERATED-END
}

// Phi returns the specific potential energy evaluated at the bin edges of the
// RadialProfile in units of (km/s)^2. mp must bin in Msun. The potential is
// zero at infinity.
//
// mode can be set to "inner", "outer", or "uniform" to determine how particles
// are assumed to be distributed within a a bin. "inner" means that they are
// all located infintessimally outside the inner edge, "outer" means they
// are all located infintessimally inside the outer edge, and "uniform" means
// that the particles are treated as a being continuously distributed throughout
// the shell at a constant density per unit volume.
func (prof *RadialProfile) Phi(mp float64, mode string, pbuf *RadialProfileBuffer, buf ...[]float64) []float64 {
	// AI-GENERATED-BEGIN: v=1; task="plan radial profile implementation"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	// Implementation plan:
	// - Reject unknown modes. Set pbuf = pbuf.Resize(...) so a nil input
	//   allocates workspace. For n bins, request 1 integer buffer and 2 float
	//   buffers: intSizes = [n+1], floatSizes = [n+1, n+1].
	//   Ints[0] holds enclosed counts at n+1 edges; Floats[0] holds edge
	//   radii; Floats[1] holds suffix sums of inverse-radius-weighted counts.
	// - Generate radii R[i] = 10^(LogRMin+i*DLogR). Build enclosed counts
	//   from NInner and a prefix sum of N using int64 arithmetic.
	// - For bin edges a,b, weight its count by q = 1/a for inner mode,
	//   q = 1/b for outer mode, or
	//   q = (1.5*(1+t)/(1+t+t*t))/b, with t = a/b, for uniform mode.
	//   This is the constant-volume-density shell integral with b-a
	//   canceled to avoid subtractive loss and radii scaled by b to avoid
	//   overflow or underflow from squaring physical radii.
	// - Build suffix sums of N[i]*q[i]. At edge i, evaluate
	//   -GCosmo*mp*(enclosed[i]/R[i] + suffix[i]); suffix[n] is zero.
	// - Grow buf[0] to n+1 when supplied, otherwise allocate the result.
	//   Return output independent of scratch, so workspace reuse is safe.
	// AI-GENERATED-END
	// AI-GENERATED-BEGIN: v=1; task="implement radial profile contracts"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if mode != "inner" && mode != "outer" && mode != "uniform" {
		panic("RadialProfile.Phi requires inner, outer, or uniform mode")
	}

	n := len(prof.N)
	pbuf = pbuf.Resize([]int{n + 1}, []int{n + 1, n + 1})
	counts, radii, suffix := pbuf.Ints[0], pbuf.Floats[0], pbuf.Floats[1]
	counts[0] = int64(prof.NInner)
	for i := range radii {
		radii[i] = math.Pow(10, prof.LogRMin+float64(i)*prof.DLogR)
		if i < n {
			counts[i+1] = counts[i] + int64(prof.N[i])
		}
	}
	for i := n - 1; i >= 0; i-- {
		q := 0.0
		a, b := radii[i], radii[i+1]
		switch mode {
		case "inner":
			q = 1 / a
		case "outer":
			q = 1 / b
		case "uniform":
			// Scale by b to avoid squaring large or tiny physical radii.
			ratio := a / b
			q = (1.5 * (1 + ratio) / (1 + ratio + ratio*ratio)) / b
		}
		suffix[i] = suffix[i+1]
		if prof.N[i] != 0 {
			suffix[i] += float64(prof.N[i]) * q
		}
	}

	var phi []float64
	if len(buf) > 0 {
		phi = buf[0]
	}
	phi = slices.Grow(phi, max(0, n+1-len(phi)))[:n+1]
	for i := range phi {
		phi[i] = -GCosmo * mp * (float64(counts[i])/radii[i] + suffix[i])
	}
	return phi
	// AI-GENERATED-END
}

// Interpolate interpolates a radial function evaluated at the profile's bin
// edges and tabulated in the array y at the radii |x_i - x0|. Interpolation
// is linear in radius. Values outside [r_min, r_max] are set to NaN.
func (prof *RadialProfile) Interpolate(y []float64, x [][3]float32, pbuf *RadialProfileBuffer, buf ...[]float64) []float64 {
	// AI-GENERATED-BEGIN: v=1; task="plan radial profile implementation"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	// Implementation plan:
	// - Require len(y) == len(N)+1. Set pbuf = pbuf.Resize(...) so a nil
	//   input allocates workspace. For n bins, request 0 integer buffers and
	//   1 float buffer: intSizes = [], floatSizes = [n+1].
	//   Floats[0] holds the n+1 physical edge radii; no integer scratch.
	// - Grow buf[0] to len(x) when supplied, otherwise allocate the result.
	// - Compute each radius relative to X0 in float64. Return NaN outside
	//   the closed edge interval and for NaN radii.
	// - Return y[0] and y[n] at the endpoints. For other radii, locate the
	//   bracketing edges using log radius and correct against physical edges.
	// - Return an exact edge's tabulated value directly; otherwise evaluate
	//   y[i] + (y[i+1]-y[i])*(r-R[i])/(R[i+1]-R[i]).
	// - Keep the output independent of scratch for subsequent buffer reuse.
	// AI-GENERATED-END
	// AI-GENERATED-BEGIN: v=1; task="implement radial profile contracts"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	n := len(prof.N)
	if len(y) != n+1 {
		panic("RadialProfile.Interpolate requires one y value per bin edge")
	}

	pbuf = pbuf.Resize(nil, []int{n + 1})
	radii := pbuf.Floats[0]
	for i := range radii {
		radii[i] = math.Pow(10, prof.LogRMin+float64(i)*prof.DLogR)
	}
	var out []float64
	if len(buf) > 0 {
		out = buf[0]
	}
	out = slices.Grow(out, max(0, len(x)-len(out)))[:len(x)]
	for i := range x {
		r2 := 0.0
		for dim := range 3 {
			dx := float64(x[i][dim]) - prof.X0[dim]
			r2 += dx * dx
		}
		r := math.Sqrt(r2)
		switch {
		case math.IsNaN(r) || r < radii[0] || r > radii[n]:
			out[i] = math.NaN()
		case r == radii[0]:
			out[i] = y[0]
		case r == radii[n]:
			out[i] = y[n]
		default:
			bin := prof.binIndex(r)
			if r == radii[bin+1] {
				out[i] = y[bin+1]
				continue
			}
			fraction := (r - radii[bin]) / (radii[bin+1] - radii[bin])
			out[i] = y[bin] + (y[bin+1]-y[bin])*fraction
		}
	}
	return out
	// AI-GENERATED-END
}

// AI-GENERATED-BEGIN: v=1; task="implement radial profile contracts"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"

// binIndex returns the bin containing r under the (inner, outer] convention.
// The caller supplies a finite radius in (rMin, rMax] and a nonempty grid.
func (prof *RadialProfile) binIndex(r float64) int {
	bin := int((math.Log10(r) - prof.LogRMin) / prof.DLogR)
	bin = max(0, min(bin, len(prof.N)-1))
	for bin > 0 && r <= math.Pow(10,
		prof.LogRMin+float64(bin)*prof.DLogR) {
		bin--
	}
	for bin < len(prof.N)-1 && r > math.Pow(10,
		prof.LogRMin+float64(bin+1)*prof.DLogR) {
		bin++
	}
	return bin
}

// AI-GENERATED-END
