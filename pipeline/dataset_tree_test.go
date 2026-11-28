package pipeline

import (
	"path"
	"slices"
	"testing"
)

// AI-GENERATED-BEGIN: v=1; task="output-branch-missing"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
func TestHostFlags(t *testing.T) {
	tests := []struct {
		name  string
		index int
		flags []bool
		want  []byte
	}{
		{name: "empty"},
		{name: "local", flags: []bool{false}, want: []byte{0}},
		{name: "shared", flags: []bool{true}, want: []byte{1}},
		{name: "mixed", flags: []bool{false, true, false}, want: []byte{0, 1, 0}},
		{name: "shared cache", index: -1, flags: []bool{false}, want: []byte{0}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pipe := &Pipeline{Dir: t.TempDir()}
			tree := &Tree{}
			tree.Init(pipe)
			fname := path.Join(pipe.Dir, "Tree.h5")
			n := len(test.flags)
			tracks := &Tracks{
				N: 1, NHalo: 1, MaxSnap: 0,
				Edges: []int{0, 1}, Error: []byte{0},
				Starts: []int{0}, IsReverseSub: [][]bool{make([]bool, n)},
				HostEdges: []int{0, n}, HostBranch: make([]int, n),
				HostFirstSnap: make([]int, n), HostLastSnap: make([]int, n),
				BranchMissing: test.flags,
			}
			for i := range tracks.HostBranch {
				tracks.HostBranch[i] = i + 5
			}
			data := newTreeData()
			data.L, data.Mp = 100, 1
			data.Scale = []float64{1}
			data.FileName = "test tree"
			data.I["id"] = []int{1}
			assignTracksToTree(data, tracks, "hosts")
			cacheReverseSub(data, newHaloes(data), tracks)
			if got, want := data.HB["BranchMissing"], test.want; !slices.Equal(got, want) {
				// Check the documented 0/1 encoding before writing the file.
				t.Errorf("Encode host flags %v: got %v, want %v", test.flags, got, want)
			}

			args := &TreeArgs{Index: test.index, Overwrite: true}
			if err := tree.Write(fname, args, data); err != nil {
				// Report write failures for the requested block index.
				t.Fatalf("Write host flags at block %d: %v", test.index, err)
			}
			args.Names = []string{"/Hosts/Branch", "/Hosts/BranchMissing"}
			out := &TreeData{}
			if err := tree.Read(fname, args, out); err != nil {
				// Exercise byte reading from Hosts alongside integer reading.
				t.Fatalf("Read host flags at block %d: %v", test.index, err)
			}
			if got, want := out.HB["BranchMissing"], test.want; !slices.Equal(got, want) {
				// Empty and populated flag arrays must survive a round trip.
				t.Errorf("Round-trip host flags %v: got %v, want %v", test.flags, got, want)
			}
			if got, want := out.HI["Branch"], tracks.HostBranch; !slices.Equal(got, want) {
				// Flag persistence must preserve the aligned branch indices.
				t.Errorf("Round-trip host branches: got %v, want %v", got, want)
			}
			if test.index == -1 {
				cache, err := initMissingHostInfo(fname, tree)
				if err != nil {
					// Shared-cache initialization must load the new flag field.
					t.Fatalf("Load host flags from shared cache: %v", err)
				}
				if got, want := cache.Tracks.BranchMissing, test.flags; !slices.Equal(got, want) {
					// Cache reconstruction must restore the boolean flags.
					t.Errorf("Shared-cache host flags: got %v, want %v", got, want)
				}
			}
		})
	}
}

// AI-GENERATED-END
