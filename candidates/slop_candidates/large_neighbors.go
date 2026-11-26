package candidates

// AI-GENERATED-BEGIN: v=1; task="reuse sorted neighbor queries"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"slices"

	"github.com/phil-mansfield/gravitree"
)

// largeNeighbors selects the exact k nearest other particles without sorting
// the selected indices. Distance ties choose the smaller original index.
// Its buffers are reused; callers must consume each result before querying.
type largeNeighbors struct {
	tree   *gravitree.Tree
	x      [][3]float64
	k      int
	radius float64
	idx    []int
	r2     []float64
}

func (q *largeNeighbors) neighbors(i int) []int {
	k := min(q.k, len(q.x)-1)
	if k <= 0 {
		return q.idx[:0]
	}
	if q.radius == 0 {
		q.radius = q.tree.Root.RMax *
			math.Cbrt(float64(k)/float64(len(q.x)))
	}
	for {
		if q.radius == 0 || k == len(q.x)-1 {
			q.idx = q.idx[:0]
			for j := range q.x {
				q.idx = append(q.idx, j)
			}
		} else {
			q.idx = q.tree.SearchSphere(q.x[i],
				math.Nextafter(q.radius, math.Inf(1)), q.idx)
		}
		out := q.idx[:0]
		for _, j := range q.idx {
			if j != i {
				out = append(out, j)
			}
		}
		q.idx = out
		if len(q.idx) >= k {
			break
		}
		q.radius *= 2
	}
	q.r2 = slices.Grow(q.r2[:0], len(q.idx))[:len(q.idx)]
	for j, index := range q.idx {
		q.r2[j] = distance2(q.x[i], q.x[index])
	}
	q.selectFirst(k)
	q.idx = q.idx[:k]
	maxR2 := 0.0
	for _, r2 := range q.r2[:k] {
		maxR2 = max(maxR2, r2)
	}
	q.radius = math.Sqrt(maxR2)
	return q.idx
}

func (q *largeNeighbors) less(i, j int) bool {
	return q.r2[i] < q.r2[j] ||
		q.r2[i] == q.r2[j] && q.idx[i] < q.idx[j]
}

func (q *largeNeighbors) swap(i, j int) {
	q.idx[i], q.idx[j] = q.idx[j], q.idx[i]
	q.r2[i], q.r2[j] = q.r2[j], q.r2[i]
}

// Partition around a median-of-three pivot until the first k entries are
// the k smallest (distance,index) pairs. Neither partition needs sorting.
func (q *largeNeighbors) selectFirst(k int) {
	if k == len(q.idx) {
		return
	}
	lo, hi := 0, len(q.idx)-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if q.less(mid, lo) {
			q.swap(mid, lo)
		}
		if q.less(hi, lo) {
			q.swap(hi, lo)
		}
		if q.less(hi, mid) {
			q.swap(hi, mid)
		}
		q.swap(mid, hi)
		pivot := lo
		for j := lo; j < hi; j++ {
			if q.less(j, hi) {
				q.swap(j, pivot)
				pivot++
			}
		}
		q.swap(pivot, hi)
		if pivot == k-1 {
			return
		} else if pivot < k-1 {
			lo = pivot + 1
		} else {
			hi = pivot - 1
		}
	}
}

func largeKernelDensity(q *largeNeighbors) []float64 {
	k := min(q.k, len(q.x)-1)
	r := make([]float64, k+1)
	rho := make([]float64, len(q.x))
	for i := range q.x {
		idx := q.neighbors(i)
		r[0] = 0
		for j, neighbor := range idx {
			r[j+1] = math.Sqrt(distance2(q.x[i], q.x[neighbor]))
		}
		// Sorting scalar distances preserves the original summation order.
		slices.Sort(r)
		if r[len(r)-1] == 0 {
			rho[i] = math.Inf(1)
		} else {
			rho[i] = M4Density(r, 3)
		}
	}
	return rho
}

// AI-GENERATED-END
