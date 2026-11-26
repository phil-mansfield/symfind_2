package candidates

import (
	"math"
	"slices"

	"github.com/phil-mansfield/gravitree"
)

// Note that this assumes that h corresponds to a fixed k, like it did in the
// original Symifnd-1 paper. This could be imporved to a gadget-4 style
// Newton-optimisation which attempts to get a fixed rho*h^3/m.

// Unitless and unnormalised M4 SPH kernel evaluated at a single point.
func M4Kernel[F Float](q F) F {
	qq := float64(q)
	if q < 0.5 {
		return F(1 - 6*qq*qq + 6*qq*qq*qq)
	} else if q < 1 {
		t := 1 - qq
		return F(2 * t * t * t)
	} else {
		return 0
	}
}

// Compute the M4 density at a point assuming the h = max(r). r must be sorted.
func M4Density[F Float](r []F, dim int) F {
	h := float64(r[len(r)-1])
	norm := 8 / math.Pi * math.Pow(h, -float64(dim))

	sum := 0.0
	for i := range r {
		sum += M4Kernel(float64(r[i]) / h)
	}

	return F(norm * sum)
}

// Compute the SPH-weighted average of x.
func M4ScalarAverage[F Float](r []F, x []F, dim int) F {
	// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if len(r) == 0 || len(r) != len(x) {
		panic("M4ScalarAverage requires matching nonempty distances and values")
	}
	h := slices.Max(r)
	sum, weight := 0.0, 0.0
	for i := range r {
		w := 1.0
		if h > 0 {
			w = M4Kernel(float64(r[i]) / float64(h))
		}
		sum += w * float64(x[i])
		weight += w
	}
	if weight == 0 {
		panic("M4ScalarAverage has zero kernel weight")
	}
	return F(sum / weight)
	// AI-GENERATED-END
}

// M4VectorAverage averages vectors with the same weights as M4ScalarAverage.
func M4VectorAverage[F Float](r []F, x [][3]F, dim int) [3]F {
	// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if len(r) == 0 || len(r) != len(x) {
		panic("M4VectorAverage requires matching nonempty distances and vectors")
	}
	values := make([]F, len(x))
	var out [3]F
	for d := range out {
		for i := range x {
			values[i] = x[i][d]
		}
		out[d] = M4ScalarAverage(r, values, dim)
	}
	return out
	// AI-GENERATED-END
}

// Writes k-NN-based SPH densities to rho.
func DensityKNN_M4(tree *gravitree.Tree, x [][3]float64, k int, rhoBuf ...[]float64) []float64 {
	var rho []float64
	if len(rhoBuf) > 0 {
		rho = rhoBuf[0]
		rho = slices.Grow(rho, len(x))[:len(x)]
	} else {
		rho = make([]float64, len(x))
	}

	// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if len(x) == 0 {
		return rho
	}
	if k < 0 || len(tree.Points) != len(x) {
		panic("DensityKNN_M4 requires nonnegative k and original tree positions")
	}
	k = min(k, max(0, len(x)-1))
	r, idx := make([]float64, k+1), make([]int, 0, k)
	for i := range x {
		idx = otherNeighbors(tree, x, i, k, idx)
		// The central particle contributes mass but does not count toward k.
		r[0] = 0
		for j, neighbor := range idx {
			r[j+1] = math.Sqrt(distance2(x[i], x[neighbor]))
		}
		if r[len(r)-1] == 0 {
			// A zero-volume sample has formally infinite density.
			rho[i] = math.Inf(1)
		} else {
			rho[i] = M4Density(r, 3)
		}
	}
	// AI-GENERATED-END

	return rho
}

// FindPeaks is a very niche function that returns the density peak
// corresponding to a set of points, x0, within a larger set of points with
// densities given by x and rho. This is essentially a Subfind function. This
// search is performed by successive kNN searches on k neighbours each.
func FindPeaks(tree *gravitree.Tree, x [][3]float64, rho []float64, x0 [][3]float64, k int, peakBuf ...[]int) []int {
	var peaks []int
	if len(peakBuf) > 0 {
		peaks = peakBuf[0]
		peaks = slices.Grow(peaks, len(x0))[:len(x0)]
	} else {
		peaks = make([]int, len(x0))
	}

	idx := make([]int, k+1)

	for i := range x0 {
		j := -1
		for {
			if j == -1 {
				idx = tree.SearchKNN(x0[i], k+1, idx)
			} else {
				idx = tree.SearchKNN(x[j], k+1, idx)
			}

			iMax := idx[0]
			for l := 1; l < len(idx); l++ {
				if rho[idx[l]] > rho[iMax] {
					iMax = idx[l]
				}
			}

			// this feels very clumsy
			if iMax == j {
				break
			} else {
				j = iMax
			}
		}
		peaks[i] = j
	}

	return peaks
}
