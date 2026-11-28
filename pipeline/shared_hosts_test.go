package pipeline

import (
	"path"
	"slices"
	"strings"
	"testing"
)

// AI-GENERATED-BEGIN: v=1; task="cache-shared-host-classifications"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
func hostFixture(ids, upids []int, offset int) *TreeData {
	data := newTreeData()
	data.L, data.Mp = 100, 1
	data.NSnap, data.NHalo = 3, len(ids)
	data.Scale = []float64{0.5, 0.75, 1}
	data.FileName = "host fixture"
	data.I["id"], data.I["upid"] = ids, upids
	for _, name := range []string{"desc_id", "Snap_num", "Depth_first_ID"} {
		data.I[name] = make([]int, len(ids))
	}
	for _, name := range []string{"mvir", "x", "y", "z"} {
		data.F[name] = make([]float64, len(ids))
	}
	for i, id := range ids {
		data.I["Snap_num"][i] = 2 - i%3
		data.I["Depth_first_ID"][i] = offset + i
		data.I["desc_id"][i] = -1
		if i%3 != 0 {
			data.I["desc_id"][i] = ids[i-1]
		}
		data.F["mvir"][i] = float64(100 - id)
	}
	return data
}

type hostReference struct {
	id, first, last int
}

func hostReferences(h *Haloes, tracks *Tracks, branch int, sharedIDs []int) []hostReference {
	out := []hostReference{}
	for j := tracks.HostStarts[branch]; j < tracks.HostEnds[branch]; j++ {
		var id int
		if tracks.BranchMissing[j] {
			id = sharedIDs[tracks.HostBranch[j]]
		} else {
			id = h.ID[tracks.Starts[tracks.HostBranch[j]]]
		}
		out = append(out, hostReference{
			id: id, first: tracks.HostFirstSnap[j], last: tracks.HostLastSnap[j],
		})
	}
	return out
}

func TestSharedHosts(t *testing.T) {
	tests := []struct {
		name              string
		source, host      []int
		sameBlock         bool
		disappearing      bool
		wantSourceReverse []bool
	}{
		{name: "foreign reversal", source: []int{-1, 21, 20}, host: []int{12, -1, -1}, wantSourceReverse: []bool{true, true}},
		{name: "later normal association", source: []int{22, -1, 20}, host: []int{-1, 11, -1}, wantSourceReverse: []bool{false, false}},
		{name: "local host with foreign history", source: []int{-1, 21, 20}, host: []int{32, -1, -1}, sameBlock: true, wantSourceReverse: []bool{false, false}},
		{name: "disappearing foreign host", source: []int{-1, 21, 20}, host: []int{-1, -1, -1}, disappearing: true, wantSourceReverse: []bool{false, false}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := hostFixture([]int{12, 11, 10}, test.source, 0)
			host := hostFixture([]int{22, 21, 20}, test.host, 3)
			inputs := []*TreeData{source, host}
			if test.disappearing {
				// Keep the host's snapshots 1 and 0, ending without a descendant.
				for name, column := range host.I {
					host.I[name] = slices.Clone(column[1:])
				}
				for name, column := range host.F {
					host.F[name] = slices.Clone(column[1:])
				}
				host.I["desc_id"][0] = -1
				host.NHalo = 2
				// An unrelated branch preserves all snapshots in the original block.
				root := hostFixture([]int{32, 31, 30}, []int{-1, -1, -1}, 6)
				appendTreeData(host, root, 0, root.NHalo)
				host.NHalo += root.NHalo
			}
			if test.sameBlock {
				appendTreeData(source, host, 0, host.NHalo)
				source.NHalo += host.NHalo
				inputs = []*TreeData{
					source, hostFixture([]int{32, 31, 30}, []int{-1, -1, -1}, 6),
				}
			}
			// This disconnected component must use the original local fallback.
			inputs = append(inputs, hostFixture(
				[]int{42, 41, 40, 52, 51, 50},
				[]int{-1, -1, -1, 42, 41, -1}, 9))
			combined := newTreeData()
			combined.L, combined.NSnap = 100, 3
			for _, input := range inputs {
				appendTreeData(combined, input, 0, input.NHalo)
			}
			all := newHaloes(combined)
			wantTracks := CalcTracks(all, "full", nil)
			wantBranch := map[int]int{}
			for i := range wantTracks.N {
				wantBranch[all.ID[wantTracks.Starts[i]]] = i
			}
			if got, want := wantTracks.IsReverseSub[wantBranch[12]], test.wantSourceReverse; !slices.Equal(got, want) {
				// Verify the fixture exercises the intended two-pass classification.
				t.Fatalf("Source reverse-subhalo reference: got %v, want %v", got, want)
			}

			pipe := &Pipeline{Dir: t.TempDir()}
			tree := &Tree{}
			tree.Init(pipe)
			pipe.Datasets = []Dataset{tree}
			stage := &AnnotateTree{}
			stage.Init(pipe)
			fname := path.Join(pipe.Dir, "Tree.h5")
			for block, input := range inputs {
				input.HI["MissingUPID"], input.HI["MissingID"] = findMissingIDs(input)
				args := &TreeArgs{Index: block, Overwrite: block == 0}
				if err := tree.Write(fname, args, input); err != nil {
					// Fixture writes must identify the original block.
					t.Fatalf("Write host fixture block %d: %v", block, err)
				}
			}
			if err := stage.collectMissingBranches(false, nil); err != nil {
				// Exercise collection, shared calculation, and cache persistence.
				t.Fatalf("Collect and cache shared host classifications: %v", err)
			}
			cache, err := initMissingHostInfo(fname, tree)
			if err != nil {
				// Reload classifications through the on-disk cache format.
				t.Fatalf("Load shared host classifications: %v", err)
			}
			shared := &TreeData{}
			if err := tree.Read(fname, &TreeArgs{Index: -1, Names: []string{"/Branches/ReverseSubID"}}, shared); err != nil {
				// Stable IDs allow host references to be compared across layouts.
				t.Fatalf("Read shared branch identities: %v", err)
			}
			if err := stage.annotate(false, nil); err != nil {
				// Exercise original-block annotation and output with the cache.
				t.Fatalf("Annotate original blocks using shared classifications: %v", err)
			}

			cachedBranches, localBranches := 0, 0
			for block := range inputs {
				data := &TreeData{}
				names := append(slices.Clone(haloTreeArgsNames),
					"/Branches/MpeakRaw", "/Branches/MpeakPre", "/Branches/Minfall")
				if err := tree.Read(fname, &TreeArgs{Index: block, Names: names}, data); err != nil {
					// Check the stored annotations as well as calculation results.
					t.Fatalf("Read annotated host fixture block %d: %v", block, err)
				}
				if err := cache.Update(block); err != nil {
					// Each block has its own missing-UPID-to-shared-branch map.
					t.Fatalf("Load host mappings for block %d: %v", block, err)
				}
				h := newHaloes(data)
				tracks := CalcTracks(h, "full", cache)
				for i := range tracks.N {
					id := h.ID[tracks.Starts[i]]
					j := wantBranch[id]
					flags, cached := cache.ReverseSubByBranch[id]
					if cached {
						cachedBranches++
					} else {
						localBranches++
					}
					if got, want := tracks.IsReverseSub[i], wantTracks.IsReverseSub[j]; !slices.Equal(got, want) {
						// Cached and locally calculated final flags must match the reference.
						t.Errorf("Branch ID %d reverse-subhalo flags: got %v, want %v", id, got, want)
					}
					if got, want := tracks.IsReverseMerger[i], wantTracks.IsReverseMerger[j]; !slices.Equal(got, want) {
						// Foreign hosts cannot merge into another original block.
						t.Errorf("Branch ID %d reverse-merger flags: got %v, want %v", id, got, want)
					}
					if got, want := tracks.IsValidHost[i], wantTracks.IsValidHost[j]; !slices.Equal(got, want) {
						// Host status must come from the correct local/shared collection.
						t.Errorf("Branch ID %d valid-host flags: got %v, want %v", id, got, want)
					}
					gotMass := [3]float64{data.BF["MpeakRaw"][i], data.BF["MpeakPre"][i], data.BF["Minfall"][i]}
					wantMass := [3]float64{wantTracks.MpeakRaw[j], wantTracks.MpeakPre[j], wantTracks.Minfall[j]}
					if got, want := gotMass, wantMass; got != want {
						// Persisted masses must reflect the same host classifications.
						t.Errorf("Branch ID %d [MpeakRaw MpeakPre Minfall]: got %v, want %v", id, got, want)
					}
					gotHosts := hostReferences(h, tracks, i, shared.BI["ReverseSubID"])
					wantHosts := hostReferences(all, wantTracks, j, nil)
					if got, want := gotHosts, wantHosts; !slices.Equal(got, want) {
						// Compare actual host identities rather than layout-specific indices.
						t.Errorf("Branch ID %d host intervals: got %v, want %v", id, got, want)
					}
					if cached && len(flags) > 0 {
						tracks.IsReverseSub[i][0] = !flags[0]
						if got, want := cache.ReverseSubByBranch[id][0], wantTracks.IsReverseSub[j][0]; got != want {
							// Returned vectors must not alias the reusable cached result.
							t.Errorf("Branch ID %d cached flag after output mutation: got %v, want %v", id, got, want)
						}
					}
				}
			}
			if cachedBranches == 0 || localBranches == 0 {
				// Every fixture must exercise both cache hits and the local fallback.
				t.Errorf("Branches exercised: got cached=%d local=%d, want both positive", cachedBranches, localBranches)
			}
		})
	}
}

func TestReverseSubCache(t *testing.T) {
	data := newTreeData()
	data.NBranch = 3
	h := &Haloes{ID: []int{12, 22, 32}}
	tracks := &Tracks{
		N: 3, Starts: []int{0, 1, 2},
		IsReverseSub: [][]bool{{true, false, true}, {}, {false, true}},
	}
	cacheReverseSub(data, h, tracks)
	cache, err := loadReverseSubCache(data)
	if err != nil {
		// Ragged arrays, including a branch with no hosts, must decode.
		t.Fatalf("Load ragged reverse-subhalo cache: %v", err)
	}
	for i, id := range h.ID {
		got, ok := cache[id]
		if !ok {
			// An empty result must remain distinguishable from an absent branch.
			t.Errorf("Cached branch ID %d is missing", id)
			continue
		}
		if want := tracks.IsReverseSub[i]; !slices.Equal(got, want) {
			// Boolean vectors must survive packing and unpacking exactly.
			t.Errorf("Cached branch ID %d flags: got %v, want %v", id, got, want)
		}
	}

	tests := []struct {
		name       string
		n          int
		ids, edges []int
		flags      []byte
		want       string
	}{
		{name: "branch count", n: 1, ids: []int{12}, want: "branch counts"},
		{name: "last offset", n: 1, ids: []int{12}, edges: []int{0, 2}, flags: []byte{0}, want: "flag offsets"},
		{name: "decreasing offsets", n: 2, ids: []int{12, 22}, edges: []int{0, -1, 1}, flags: []byte{0}, want: "offsets"},
		{name: "duplicate IDs", n: 2, ids: []int{12, 12}, edges: []int{0, 1, 1}, flags: []byte{0}, want: "Duplicate branch ID"},
		{name: "invalid flag", n: 1, ids: []int{12}, edges: []int{0, 1}, flags: []byte{2}, want: "flag 2"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := newTreeData()
			data.NBranch = test.n
			data.BI["ReverseSubID"], data.BI["ReverseSubEdges"] = test.ids, test.edges
			data.BB["ReverseSub"] = test.flags
			_, err := loadReverseSubCache(data)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				// Invalid cache layouts must report their specific inconsistency.
				t.Errorf("Load %s cache: got error %v, want error containing %q", test.name, err, test.want)
			}
		})
	}
}

// AI-GENERATED-END
