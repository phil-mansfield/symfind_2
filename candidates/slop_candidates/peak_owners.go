package candidates

// AI-GENERATED-BEGIN: v=1; task="implement VariantA and smooth particle masks"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"cmp"
	"math"
	"slices"

	"github.com/phil-mansfield/gravitree"
)

func distance2(a, b [3]float64) float64 {
	sum := 0.0
	for d := range a {
		dx := a[d] - b[d]
		sum += dx * dx
	}
	return sum
}

// otherNeighbors returns k other particles, sorted by distance then index.
// x must be the original positions used to construct tree. At distance ties,
// search the boundary sphere so tree traversal cannot select the tied subset.
func otherNeighbors(tree *gravitree.Tree, x [][3]float64,
	i, k int, buf []int) []int {
	k = min(k, len(x)-1)
	if k <= 0 {
		return buf[:0]
	}
	// AI-GENERATED-BEGIN: v=1; task="reuse sorted neighbor queries"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	// An extra neighbor tells us whether the requested boundary has ties.
	// Without a boundary tie, KNN already contains the entire chosen set.
	buf = tree.SearchKNN(x[i], k+2, buf)
	boundary := distance2(x[i], x[buf[k]])
	if len(buf) > k+1 && boundary == distance2(x[i], x[buf[k+1]]) {
		if boundary == 0 {
			// Squaring Nextafter(0,+Inf) underflows in SearchSphere.
			buf = buf[:0]
			for j := range x {
				if distance2(x[i], x[j]) == 0 {
					buf = append(buf, j)
				}
			}
		} else {
			h := math.Sqrt(boundary)
			buf = tree.SearchSphere(x[i], math.Nextafter(h, math.Inf(1)), buf)
		}
		slices.SortFunc(buf, func(a, b int) int {
			if order := cmp.Compare(distance2(x[i], x[a]),
				distance2(x[i], x[b])); order != 0 {
				return order
			}
			return cmp.Compare(a, b)
		})
	} else {
		buf = buf[:k+1]
		// KNN sorts distances, but only equal-distance groups need index order.
		for start := 0; start < len(buf); {
			end := start + 1
			r2 := distance2(x[i], x[buf[start]])
			for end < len(buf) && distance2(x[i], x[buf[end]]) == r2 {
				end++
			}
			if end-start > 1 {
				slices.Sort(buf[start:end])
			}
			start = end
		}
	}
	// AI-GENERATED-END
	out := buf[:0]
	for _, j := range buf {
		if j != i {
			out = append(out, j)
		}
	}
	return out[:k]
}

// PeakOwners assigns each particle to a peak in descending density order.
// Labels are original particle indices. Equal densities favor smaller indices.
// At saddles, active representatives merge into the densest peak, but labels
// assigned to earlier particles remain fixed. k excludes the current particle.
func PeakOwners(tree *gravitree.Tree, x [][3]float64, rho []float64,
	k int, ownerBuf ...[]int) []int {
	if k < 0 || len(x) != len(rho) || len(tree.Points) != len(x) {
		panic("PeakOwners requires matching positions/densities and nonnegative k")
	}
	// AI-GENERATED-BEGIN: v=1; task="reuse sorted neighbor queries"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	idx := make([]int, 0, min(k, len(x)))
	return peakOwnersByNeighbors(x, rho, k, ownerBuf, func(i int) []int {
		idx = otherNeighbors(tree, x, i, k, idx)
		return idx
	})
}

func peakOwnersByNeighbors(x [][3]float64, rho []float64, k int,
	ownerBuf [][]int, neighbors func(int) []int) []int {
	// AI-GENERATED-END
	owner := GetBuffer(ownerBuf, len(x))
	parent, order := make([]int, len(x)), make([]int, len(x))
	for i := range x {
		if math.IsNaN(rho[i]) {
			panic("PeakOwners requires densities without NaNs")
		}
		owner[i], parent[i], order[i] = -1, i, i
	}
	slices.SortFunc(order, func(a, b int) int {
		if c := cmp.Compare(rho[b], rho[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	rank := make([]int, len(x))
	for i, j := range order {
		rank[j] = i
	}
	roots := make([]int, 0, min(k, len(x)))
	for _, i := range order {
		idx := neighbors(i)
		roots = roots[:0]
		best := i
		for _, j := range idx {
			if owner[j] < 0 {
				continue
			}
			root := peakRoot(parent, owner[j])
			roots = append(roots, root)
			if rank[root] < rank[best] {
				best = root
			}
		}
		owner[i] = best
		for _, root := range roots {
			parent[root] = best
		}
	}
	return owner
}

func peakRoot(parent []int, i int) int {
	for parent[i] != i {
		parent[i] = parent[parent[i]]
		i = parent[i]
	}
	return i
}

// VotePeak returns the peak with most core votes, or -1 if a voter is absent,
// non-smooth, or duplicated. Equal vote counts favor the smaller peak index.
// ids and owners describe only the smooth particles, in matching order.
func VotePeak(ids []int64, owners []int, cores []int64) int {
	if len(ids) != len(owners) {
		panic("VotePeak requires matching IDs and owners")
	}
	index := make(map[int64]int, len(ids))
	for i, id := range ids {
		index[id] = i
	}
	votes := make(map[int]int, len(cores))
	seen := make(map[int64]bool, len(cores))
	best, count := -1, 0
	for _, id := range cores {
		i, found := index[id]
		if !found || seen[id] || owners[i] < 0 {
			return -1
		}
		seen[id] = true
		peak := owners[i]
		votes[peak]++
		if votes[peak] > count || votes[peak] == count && peak < best {
			best, count = peak, votes[peak]
		}
	}
	return best
}

// AI-GENERATED-END
