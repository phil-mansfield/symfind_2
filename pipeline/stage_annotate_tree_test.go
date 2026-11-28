package pipeline

import (
	"path"
	"slices"
	"testing"
)

// Phil's note: these are regression tests associated with the AI-assesed bug
// fixes. I've kept them here because there's no reason to delete a perfectly
// good test, but they are focused on specific bugs.

// AI-GENERATED-BEGIN: v=1; task="no-missing-upids"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
func TestEmptySharedCache(t *testing.T) {
	tests := []struct {
		name    string
		nBlocks int
	}{
		{name: "one block", nBlocks: 1},
		{name: "two blocks", nBlocks: 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pipe := &Pipeline{Dir: t.TempDir()}
			tree := &Tree{}
			tree.Init(pipe)
			pipe.Datasets = []Dataset{tree}
			stage := &AnnotateTree{}
			stage.Init(pipe)
			fname := path.Join(pipe.Dir, "Tree.h5")

			for block := range test.nBlocks {
				data := newTreeData()
				data.L, data.Mp = 100, 1
				data.NSnap, data.NHalo = 1, 1
				data.Scale = []float64{1}
				data.FileName = "test tree"
				data.I = map[string][]int{
					"id": {block + 1}, "desc_id": {-1}, "upid": {-1},
					"Depth_first_ID": {block + 1}, "Snap_num": {0},
				}
				data.F = map[string][]float64{
					"mvir": {1}, "x": {0}, "y": {0}, "z": {0},
				}
				data.HI["MissingUPID"] = []int{}
				data.HI["MissingID"] = []int{}
				args := &TreeArgs{Index: block, Overwrite: block == 0}
				if err := tree.Write(fname, args, data); err != nil {
					// Report fixture creation failures with the source block.
					t.Fatalf("Write block %d: %v", block, err)
				}
			}

			if err := stage.collectMissingBranches(false, nil); err != nil {
				// Collection must accept an entirely empty missing-host set.
				t.Fatalf("Collect %d blocks without missing hosts: %v", test.nBlocks, err)
			}
			cache, err := initMissingHostInfo(fname, tree)
			if err != nil {
				// An empty shared block has no annotation datasets to load.
				t.Fatalf("Load empty shared cache: %v", err)
			}
			if got, want := cache.Tracks.N, 0; got != want {
				// The empty cache must not contain a phantom branch.
				t.Errorf("Empty shared branch count: got %d, want %d", got, want)
			}
			if got, want := cache.Tracks.MaxSnap, 0; got != want {
				// Preserve the simulation snapshot extent even with no rows.
				t.Errorf("Empty shared final snapshot: got %d, want %d", got, want)
			}
			if got, err := stage.getNBlocks(); err != nil {
				// The ordinary block count must remain readable.
				t.Fatalf("Read ordinary block count: %v", err)
			} else if want := test.nBlocks; got != want {
				// The shared block must not increase the ordinary block count.
				t.Errorf("Ordinary block count: got %d, want %d", got, want)
			}

			for block := range test.nBlocks {
				if err := cache.Update(block); err != nil {
					// Empty per-block mappings must load without special input.
					t.Fatalf("Load empty mapping for block %d: %v", block, err)
				}
				if len(cache.UPID) != 0 || len(cache.Branch) != 0 {
					// Neither lookup array should acquire entries during loading.
					t.Errorf("Block %d empty mapping: got UPID=%v Branch=%v, want both empty", block, cache.UPID, cache.Branch)
				}
			}
			if err := stage.annotate(false, nil); err != nil {
				// Ordinary blocks must annotate with an empty shared cache.
				t.Fatalf("Annotate %d blocks without missing hosts: %v", test.nBlocks, err)
			}

			for block := range test.nBlocks {
				args := &TreeArgs{Index: block, Names: []string{
					"/Data/id", "/Branches/Edges", "/Branches/MpeakRaw",
				}}
				data := &TreeData{}
				if err := tree.Read(fname, args, data); err != nil {
					// Read back both original rows and calculated annotations.
					t.Fatalf("Read annotated block %d: %v", block, err)
				}
				if got, want := data.I["id"], []int{block + 1}; !slices.Equal(got, want) {
					// Annotation must leave the original raw IDs unchanged.
					t.Errorf("Block %d raw IDs: got %v, want %v", block, got, want)
				}
				if got, want := data.BI["Edges"], []int{0, 1}; !slices.Equal(got, want) {
					// Each fixture contains exactly one complete branch.
					t.Errorf("Block %d branch edges: got %v, want %v", block, got, want)
				}
				if got, want := data.BF["MpeakRaw"], []float64{1}; !slices.Equal(got, want) {
					// Successful annotation must persist the calculated mass.
					t.Errorf("Block %d peak mass: got %v, want %v", block, got, want)
				}
			}
		})
	}
}

// AI-GENERATED-END

// AI-GENERATED-BEGIN: v=1; task="missing-host-ordering"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
func TestHostGroups(t *testing.T) {
	tests := []struct {
		name        string
		snap        []int
		branch      []int
		missing     []bool
		wantBranch  []int
		wantFirst   []int
		wantLast    []int
		wantMissing []bool
	}{
		{name: "empty"},
		{
			name: "repeated local host",
			snap: []int{12, 10}, branch: []int{5, 5},
			missing:    []bool{false, false},
			wantBranch: []int{5}, wantFirst: []int{10},
			wantLast: []int{12}, wantMissing: []bool{false},
		},
		{
			name: "equal local and shared indices",
			snap: []int{10, 11}, branch: []int{5, 5},
			missing:    []bool{false, true},
			wantBranch: []int{5, 5}, wantFirst: []int{10, 11},
			wantLast: []int{10, 11}, wantMissing: []bool{false, true},
		},
		{
			name: "interleaved namespaces",
			snap: []int{12, 10, 13, 11}, branch: []int{5, 5, 5, 5},
			missing:    []bool{true, false, true, false},
			wantBranch: []int{5, 5}, wantFirst: []int{10, 12},
			wantLast: []int{11, 13}, wantMissing: []bool{false, true},
		},
		{
			name: "distinct indices",
			snap: []int{20, 10, 12, 22}, branch: []int{9, 3, 3, 9},
			missing:    []bool{true, false, false, true},
			wantBranch: []int{3, 9}, wantFirst: []int{10, 20},
			wantLast: []int{12, 22}, wantMissing: []bool{false, true},
		},
		{
			name: "shared host occurs first",
			snap: []int{4, 9}, branch: []int{5, 5},
			missing:    []bool{true, false},
			wantBranch: []int{5, 5}, wantFirst: []int{4, 9},
			wantLast: []int{4, 9}, wantMissing: []bool{true, false},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotBranch, gotFirst, gotLast, gotMissing := CondenseHostInfo(
				test.snap, test.branch, test.missing)
			if got, want := gotBranch, test.wantBranch; !slices.Equal(got, want) {
				// Distinct namespace/index pairs must produce separate hosts.
				t.Errorf("Host branches for indices %v, missing %v: got %v, want %v", test.branch, test.missing, got, want)
			}
			if got, want := gotFirst, test.wantFirst; !slices.Equal(got, want) {
				// Each host interval must begin at its earliest observation.
				t.Errorf("First snapshots for snapshots %v: got %v, want %v", test.snap, got, want)
			}
			if got, want := gotLast, test.wantLast; !slices.Equal(got, want) {
				// Each host interval must end at its latest observation.
				t.Errorf("Last snapshots for snapshots %v: got %v, want %v", test.snap, got, want)
			}
			if got, want := gotMissing, test.wantMissing; !slices.Equal(got, want) {
				// Namespace flags must follow their hosts through both sorts.
				t.Errorf("Host namespaces for indices %v, missing %v: got %v, want %v", test.branch, test.missing, got, want)
			}
		})
	}
}

// AI-GENERATED-END
