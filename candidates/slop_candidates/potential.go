package candidates

import (
	"fmt"
	"math"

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

// AI-GENERATED-BEGIN: v=1; task="select potential evaluation method"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
type PotentialMethodFlag int

const (
	Spherical PotentialMethodFlag = iota
	Tree
)

// AI-GENERATED-END

// EnergyOptions is a set of optional arguments to IterativeUnbinding and
// CenterOfMass.
type EnergyOptions struct {
	// AI-GENERATED-BEGIN: v=1; task="select potential evaluation method"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	// Spherical is the default and includes each particle's own shell.
	// Tree uses gravitree with Plummer softening and excludes self pairs.
	PotentialMethod PotentialMethodFlag

	// Used only for Tree. Nil selects gravitree defaults.
	TreeOptions *gravitree.TreeOptions
	// AI-GENERATED-END

	UpdateMethod UpdateMethodFlag // How x0 and v0 are updated

	Loops int // 0 indicates to loop until convergence

	// Controls how the core is calculated. Larger number is used.
	CoreCount    int     //  The core particles are the CoreCount most-bound particles
	CoreFraction float64 // The core particles are the N*CoreFraction most-bound particles
	// AI-GENERATED-BEGIN: v=1; task="share fixed-particle center updates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	// CenterMask selects a fixed set of input particles for UpdateByMask.
	// Only particles still bound in the current iteration enter the means.
	CenterMask []bool
	// AI-GENERATED-END
}

// AI-GENERATED-BEGIN: v=1; task="select potential evaluation method"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"

// energyPotential returns specific potentials in (km/s)^2. Only masked
// particles contribute mass and receive a potential. The tree method uses
// pair separations rather than radii about x0.
func energyPotential[F Float](param map[string]float64, x [][3]F, x0 [3]F, ok []bool, opt EnergyOptions) []F {
	switch opt.PotentialMethod {
	case Spherical:
		return SphericalPotential(param, x, x0, ok)
	case Tree:
		// Evaluate below.
	default:
		panic("Unknown PotentialMethod")
	}

	if len(ok) != len(x) {
		panic(fmt.Sprintf("Mask of length %d supplied to energyPotential, but length of x is %d.", len(ok), len(x)))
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
	// AI-GENERATED-BEGIN: v=1; task="share fixed-particle center updates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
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

// IterativeUnbinding returns the bound mask and final position and velocity.
// Removed particles stay excluded. Loops == 0 iterates until the mask and
// center stop changing; positive Loops limits the number of evaluations.
func IterativeUnbinding[F Float](param map[string]float64, x, v [][3]F, x0, v0 [3]F, opt ...EnergyOptions) ([]bool, [3]F, [3]F) {
	if len(opt) == 0 {
		opt = []EnergyOptions{{}}
	}
	// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if len(x) != len(v) || opt[0].Loops < 0 {
		panic("IterativeUnbinding requires matching x/v lengths and nonnegative Loops")
	}
	// AI-GENERATED-END

	// Set up masks
	n := len(x)
	// AI-GENERATED-BEGIN: v=1; task="share fixed-particle center updates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if opt[0].UpdateMethod == UpdateByMask && len(opt[0].CenterMask) != n {
		panic("UpdateByMask requires one CenterMask entry per particle")
	}
	// AI-GENERATED-END
	ok := make([]bool, n)
	for i := range ok {
		ok[i] = true
	}

	nPrev := n
	for i := 0; i < opt[0].Loops || opt[0].Loops == 0; i++ {
		// AI-GENERATED-BEGIN: v=1; task="select potential evaluation method"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		E := energyPotential(param, x, x0, ok, opt[0])
		// AI-GENERATED-END
		UToE(E, v, v0)

		// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		nCurr := 0
		for i := range ok {
			ok[i] = ok[i] && E[i] < 0
			if ok[i] {
				nCurr++
			}
		}

		if nCurr == 0 {
			return ok, x0, v0
		}
		prevX, prevV := x0, v0
		// AI-GENERATED-END

		switch opt[0].UpdateMethod {
		case InputOnly: // no-op, keep old x0, v0
		case UpdateByMean, UpdateByCore:
			x0 = CenterOfMass(vec.Mask(x, ok), vec.Mask(E, ok), opt[0])
			v0 = CenterOfMass(vec.Mask(v, ok), vec.Mask(E, ok), opt[0])
		// AI-GENERATED-BEGIN: v=1; task="share fixed-particle center updates"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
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
				return ok, x0, v0
			}
			mean := EnergyOptions{UpdateMethod: UpdateByMean}
			x0 = CenterOfMass(vec.Mask(x, selected), nil, mean)
			v0 = CenterOfMass(vec.Mask(v, selected), nil, mean)
		// AI-GENERATED-END
		// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		default:
			panic("Unknown UpdateMethod")
			// AI-GENERATED-END
		}
		// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		if nCurr == nPrev && x0 == prevX && v0 == prevV {
			return ok, x0, v0
		}
		nPrev = nCurr
		// AI-GENERATED-END
	}
	// AI-GENERATED-BEGIN: v=1; task="complete iterative unbinding results"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return ok, x0, v0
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
