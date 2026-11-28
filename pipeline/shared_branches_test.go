package pipeline

import (
	"path"
	"slices"
	"strings"
	"testing"
)

// AI-GENERATED-BEGIN: v=1; task="iterative-missing-branch-finding"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
type sharedReadCounter struct {
	Dataset
	blockReads map[int]int
}

func (tree *sharedReadCounter) Read(fname string, args, data any) error {
	input := args.(*TreeArgs)
	if slices.Contains(input.Names, "/Data/upid") {
		tree.blockReads[input.Index]++
	}
	return tree.Dataset.Read(fname, args, data)
}

func TestSharedBranches(t *testing.T) {
	type blockData struct {
		id, upid, desc, snap []int
	}
	tests := []struct {
		name         string
		blocks       []blockData
		nSnap        int
		wantIDs      []int
		wantBranches int
		wantError    string
		annotate     bool
	}{
		{
			name: "no missing hosts", nSnap: 2,
			blocks: []blockData{
				{id: []int{11, 10}, upid: []int{-1, -1}, desc: []int{-1, 11}},
				{id: []int{21, 20}, upid: []int{-1, -1}, desc: []int{-1, 21}},
			},
		},
		{
			name: "chain needs repeated in-memory scans", nSnap: 2,
			blocks: []blockData{
				{
					id:   []int{51, 50, 41, 40, 31, 30, 21, 20},
					upid: []int{-1, -1, -1, -1, -1, 40, 31, -1},
					desc: []int{-1, 51, -1, 41, -1, 31, -1, 21},
				},
				{id: []int{11, 10}, upid: []int{-1, 20}, desc: []int{-1, 11}},
			},
			wantIDs: []int{41, 40, 31, 30, 21, 20, 11, 10}, wantBranches: 4,
		},
		{
			name: "incoming link at another snapshot", nSnap: 2,
			blocks: []blockData{
				{
					id: []int{31, 30, 21, 20}, upid: []int{21, -1, -1, -1},
					desc: []int{-1, 31, -1, 21},
				},
				{id: []int{11, 10}, upid: []int{-1, 20}, desc: []int{-1, 11}},
			},
			wantIDs: []int{31, 30, 21, 20, 11, 10}, wantBranches: 3,
		},
		{
			name: "multiple matches copy once", nSnap: 2,
			blocks: []blockData{
				{id: []int{21, 20}, upid: []int{-1, -1}, desc: []int{-1, 21}},
				{id: []int{11, 10}, upid: []int{21, 20}, desc: []int{-1, 11}},
			},
			wantIDs: []int{21, 20, 11, 10}, wantBranches: 2,
		},
		{
			name: "host cycle across snapshots", nSnap: 2,
			blocks: []blockData{
				{id: []int{11, 10}, upid: []int{21, -1}, desc: []int{-1, 11}},
				{id: []int{21, 20}, upid: []int{-1, 10}, desc: []int{-1, 21}},
			},
			wantIDs: []int{11, 10, 21, 20}, wantBranches: 2,
		},
		{
			name: "descendant stays outside", nSnap: 3, annotate: true,
			blocks: []blockData{
				{
					id: []int{31, 30, 21, 20}, upid: []int{-1, -1, -1, -1},
					desc: []int{-1, 31, 31, 21}, snap: []int{2, 1, 1, 0},
				},
				{
					id: []int{12, 11, 10}, upid: []int{-1, -1, 20},
					desc: []int{-1, 12, 11}, snap: []int{2, 1, 0},
				},
			},
			wantIDs: []int{21, 20, 12, 11, 10}, wantBranches: 2,
		},
		{
			name: "unresolved UPID", nSnap: 2, wantError: "999",
			blocks: []blockData{
				{id: []int{11, 10}, upid: []int{999, -1}, desc: []int{-1, 11}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pipe := &Pipeline{Dir: t.TempDir()}
			tree := &Tree{}
			tree.Init(pipe)
			fname := path.Join(pipe.Dir, "Tree.h5")
			for block, input := range test.blocks {
				data := newTreeData()
				data.L, data.Mp = 100, 2
				data.NSnap, data.NHalo = test.nSnap, len(input.id)
				data.Scale = make([]float64, test.nSnap)
				for i := range data.Scale {
					data.Scale[i] = float64(i+1) / float64(test.nSnap)
				}
				data.FileName = "test tree"
				data.I["id"], data.I["upid"] = input.id, input.upid
				data.I["desc_id"] = input.desc
				data.I["Depth_first_ID"] = make([]int, len(input.id))
				data.I["Snap_num"] = make([]int, len(input.id))
				for _, name := range []string{"mvir", "x", "y", "z"} {
					data.F[name] = make([]float64, len(input.id))
				}
				for i, id := range input.id {
					data.I["Depth_first_ID"][i] = i
					data.I["Snap_num"][i] = 1 - i%2
					data.F["mvir"][i] = float64(id)
				}
				if input.snap != nil {
					data.I["Snap_num"] = input.snap
				}
				data.HI["MissingUPID"], data.HI["MissingID"] = findMissingIDs(data)
				args := &TreeArgs{Index: block, Overwrite: block == 0}
				if err := tree.Write(fname, args, data); err != nil {
					// Fixture errors must identify the original block.
					t.Fatalf("Write closure fixture block %d: %v", block, err)
				}
			}

			counter := &sharedReadCounter{Dataset: tree, blockReads: map[int]int{}}
			shared, err := collectSharedBranches(fname, counter, len(test.blocks))
			for block := range test.blocks {
				if got, want := counter.blockReads[block], 2; got != want {
					// Read link columns once for closure and once for copying.
					t.Errorf("Block %d data reads: got %d, want %d", block, got, want)
				}
			}
			if test.wantError != "" {
				// Unresolvable references must report the offending UPID.
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Errorf("Collect shared branches: got error %v, want error containing %q", err, test.wantError)
				}
				return
			}
			if err != nil {
				// Valid collections must converge without a lookup failure.
				t.Fatalf("Collect shared branches: %v", err)
			}
			if got, want := shared.I["id"], test.wantIDs; !slices.Equal(got, want) {
				// Copy complete branches once, in original block/row order.
				t.Errorf("Shared halo IDs: got %v, want %v", got, want)
			}
			if got, want := shared.NBranch, test.wantBranches; got != want {
				// Unrelated branches must stay outside the selected collection.
				t.Errorf("Shared branch count: got %d, want %d", got, want)
			}
			if got, want := shared.NHalo, len(test.wantIDs); got != want {
				// Count copied halo rows rather than selection matches.
				t.Errorf("Shared halo count: got %d, want %d", got, want)
			}
			if got, want := shared.NSnap, test.nSnap; got != want {
				// The collection retains the simulation snapshot count.
				t.Errorf("Shared snapshot count: got %d, want %d", got, want)
			}
			wantMass := make([]float64, len(test.wantIDs))
			for i, id := range test.wantIDs {
				wantMass[i] = float64(id)
			}
			if got, want := shared.F["mvir"], wantMass; !slices.Equal(got, want) {
				// Float columns must remain aligned with the selected halo IDs.
				t.Errorf("Shared masses: got %v, want %v", got, want)
			}
			if test.annotate {
				tracks := CalcTracks(newHaloes(shared), "hosts", nil)
				if got, want := tracks.N, test.wantBranches; got != want {
					// An unselected descendant must not prevent host annotation.
					t.Errorf("Host-only branch count: got %d, want %d", got, want)
				}
			}
		})
	}
}

func TestMissingIDs(t *testing.T) {
	tests := []struct {
		name      string
		id, upid  []int
		wantUPIDs []int
		wantIDs   []int
	}{
		{
			name: "local hosts and sentinel",
			id:   []int{30, 10, 20}, upid: []int{20, -1, 10},
		},
		{
			name: "both endpoints",
			id:   []int{30, 10, 20}, upid: []int{900, 20, -1},
			wantUPIDs: []int{900}, wantIDs: []int{30, 900},
		},
		{
			name: "several sources for one host",
			id:   []int{11, 10}, upid: []int{21, 21},
			wantUPIDs: []int{21, 21}, wantIDs: []int{10, 11, 21, 21},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := &TreeData{I: map[string][]int{
				"id": test.id, "upid": test.upid,
			}}
			gotUPIDs, gotIDs := findMissingIDs(data)
			if got, want := gotUPIDs, test.wantUPIDs; !slices.Equal(got, want) {
				// Host lookup metadata must contain only unresolved host IDs.
				t.Errorf("Missing UPIDs for IDs %v, UPIDs %v: got %v, want %v", test.id, test.upid, got, want)
			}
			if got, want := gotIDs, test.wantIDs; !slices.Equal(got, want) {
				// Selection seeds must include both cross-block link endpoints.
				t.Errorf("Missing IDs for IDs %v, UPIDs %v: got %v, want %v", test.id, test.upid, got, want)
			}
		})
	}
}

// AI-GENERATED-END
