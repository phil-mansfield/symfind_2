package candidates

// AI-GENERATED-BEGIN: v=1; task="test shared tracking variants"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/phil-mansfield/gravitree"
)

func TestOtherNeighbors(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, tc := range []struct {
		name string
		grid bool
	}{
		{name: "continuous"},
		{name: "distance ties", grid: true},
	} {
		x := make([][3]float64, 120)
		for i := range x {
			for d := range x[i] {
				x[i][d] = rng.Float64()
				if tc.grid {
					x[i][d] = float64(rng.IntN(4))
				}
			}
		}
		// These seeded grids have fewer than 16 coincident points per group.
		tree := gravitree.NewTree(x, gravitree.TreeOptions{LeafSize: 16})
		for _, k := range []int{1, 16, 64, 119, 120} {
			for i := range x {
				want := make([]int, 0, len(x)-1)
				for j := range x {
					if j != i {
						want = append(want, j)
					}
				}
				slices.SortFunc(want, func(a, b int) int {
					if rank := cmp.Compare(distance2(x[i], x[a]),
						distance2(x[i], x[b])); rank != 0 {
						return rank
					}
					return cmp.Compare(a, b)
				})
				want = want[:min(k, len(want))]
				got := otherNeighbors(tree, x, i, k, nil)
				// Both paths must match a direct distance/index sort exactly.
				if !slices.Equal(got, want) {
					t.Fatalf("otherNeighbors %s, i=%d, k=%d: got %v, want %v",
						tc.name, i, k, got, want)
				}
				query := &largeNeighbors{tree: tree, x: x, k: k}
				got = slices.Clone(query.neighbors(i))
				slices.Sort(got)
				slices.Sort(want)
				// The unsorted large-kernel path must select the exact same IDs.
				if !slices.Equal(got, want) {
					t.Fatalf("large neighbors %s, i=%d, k=%d: got %v, want %v",
						tc.name, i, k, got, want)
				}
			}
			query := &largeNeighbors{tree: tree, x: x, k: k}
			wantRho := DensityKNN_M4(tree, x, k)
			gotRho := largeKernelDensity(query)
			// Sorted scalar distances must preserve density values exactly.
			if !slices.Equal(gotRho, wantRho) {
				t.Fatalf("large density %s, k=%d: got %v, want %v",
					tc.name, k, gotRho, wantRho)
			}
			wantOwners := PeakOwners(tree, x, wantRho, k)
			gotOwners := peakOwnersByNeighbors(x, gotRho, k, nil, query.neighbors)
			// Query order must not change any basin assignments.
			if !slices.Equal(gotOwners, wantOwners) {
				t.Fatalf("large owners %s, k=%d: got %v, want %v",
					tc.name, k, gotOwners, wantOwners)
			}
		}
	}
}

// AI-GENERATED-END
