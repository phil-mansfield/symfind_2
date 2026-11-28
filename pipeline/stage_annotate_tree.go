package pipeline

import (
	"cmp"
	"fmt"
	"log"
	"path"
	"runtime"
	"slices"

	"github.com/phil-mansfield/chimera/util"
	"github.com/phil-mansfield/chimera/vec"
)

type AnnotateTree struct {
	BaseStage
	Pipe *Pipeline
}

// Type checking
var _ Stage = &AnnotateTree{}

func (stage *AnnotateTree) Init(pipe *Pipeline) {
	stage.Pipe = pipe
	stage.StageName = "AnnotateTree"
	stage.StageDependencies = []string{"Config", "InputTree"}
}

func (stage *AnnotateTree) NumIDs() int {
	return 3
}

func (stage *AnnotateTree) Run(id int, check bool, args map[string]string) error {

	switch id {
	case 0:
		return stage.parse(check, args)
	case 1:
		return stage.collectMissingBranches(check, args)
	case 2:
		return stage.annotate(check, args)
	default:
		return util.Errorf("Attempted to run the annotate_tree stage with id %d. annotate_tree only takes ids less than %d.", id, stage.NumIDs())
	}
}

func (stage *AnnotateTree) parse(check bool, args map[string]string) error {
	_, _ = check, args

	tree, _ := stage.Pipe.GetDataset("Tree")
	inputTree, _ := stage.Pipe.GetDataset("InputTree")

	outArgs := &TreeArgs{}
	outData := newTreeData()

	for i, fname := range inputTree.FileNames(0) {
		log.Printf("Parsing %s", fname)
		runtime.GC()

		args := &InputTreeArgs{}
		data := &InputTreeData{}

		// Empty InputTreeArgs read all columns
		if err := inputTree.Read(fname, args, data); err != nil {
			return err
		}

		if err := sortInputTree(data); err != nil {
			return err
		}

		outData.FileName = fname
		outData.L = stage.Pipe.Config.L
		outData.Mp = stage.Pipe.Config.Mp
		outData.F = data.F
		outData.I = data.I

		outData.HI["MissingUPID"], outData.HI["MissingID"] = findMissingIDs(outData)

		scale, ok := data.F["scale"]
		if !ok {
			return util.Errorf("No column named 'scale' in tree file")
		}
		outData.Scale = unique(scale)
		outData.NSnap = len(outData.Scale)
		outData.NHalo = len(scale)

		fname := path.Join(stage.Pipe.Dir, "Tree.h5")

		// TODO: eventually needs to not keep re-opening files every time we
		// call Read and Write? Think this over. See if it matters. Need to
		// flush output eventually, though.

		outArgs.Index = i
		outArgs.Overwrite = i == 0
		outArgs.Names = data.Names
		if err := tree.Write(fname, outArgs, outData); err != nil {
			return err
		}
	}

	return nil
}

// AI-GENERATED-BEGIN: v=1; task="iterative-missing-branch-finding"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
// Phil: the AI was too eager in nuking my old funcitons here. This is basically
// just adding IDs toa function that previously only collected UPIDs.

func findMissingUPIDs(data *TreeData) []int {
	upids, _ := findMissingIDs(data)
	return upids
}

func findMissingIDs(data *TreeData) (missingUPIDs, missingIDs []int) {
	ids, upids := data.I["id"], data.I["upid"]
	// TODO: put this in a buffer somewhere
	sortedIDs := slices.Clone(ids)
	slices.Sort(sortedIDs)

	// Retain both endpoints whenever a host lies outside this block.
	for i, upid := range upids {
		if upid == -1 {
			continue
		}
		if _, ok := slices.BinarySearch(sortedIDs, upid); !ok {
			missingUPIDs = append(missingUPIDs, upid)
			missingIDs = append(missingIDs, ids[i], upid)
		}
	}
	slices.Sort(missingUPIDs)
	slices.Sort(missingIDs)
	return missingUPIDs, missingIDs
}

// AI-GENERATED-END

func (stage *AnnotateTree) collectMissingBranches(check bool, args map[string]string) error {
	_, _ = check, args

	fname := path.Join(stage.Pipe.Dir, "Tree.h5")
	tree, _ := stage.Pipe.GetDataset("Tree")
	nBlocks, err := stage.getNBlocks()
	if err != nil {
		return err
	}

	// AI-GENERATED-BEGIN: v=1; task="iterative-missing-branch-finding"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	missing, err := collectSharedBranches(fname, tree, nBlocks)
	if err != nil {
		return err
	}
	// AI-GENERATED-END

	haloes := newHaloes(missing)
	// AI-GENERATED-BEGIN: v=1; task="no-missing-upids"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	t := &Tracks{MaxSnap: missing.NSnap - 1}
	if len(haloes.ID) > 0 {
		t = CalcTracks(haloes, "hosts", nil)
		assignTracksToTree(missing, t, "hosts")
	}
	// AI-GENERATED-END

	// AI-GENERATED-BEGIN: v=1; task="cache-shared-host-classifications"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	cacheReverseSub(missing, haloes, t)
	// AI-GENERATED-END

	// -1 is the block for all boundary-cross haloes
	if err := tree.Write(fname, &TreeArgs{Index: -1}, missing); err != nil {
		return err
	}

	// Now, look up the branch indices within the missing block for every
	// missing UPID. Write to /Hosts/MissingBranch.
	for block := range nBlocks {
		args := &TreeArgs{Index: block, Names: []string{"/Hosts/MissingUPID"}}
		data := &TreeData{}
		if err := tree.Read(fname, args, data); err != nil {
			return err
		}

		upids := data.HI["MissingUPID"]
		branches := make([]int, len(upids))
		for i := range upids {
			j, ok := haloes.IDTable.Find(upids[i])
			if !ok {
				panic(fmt.Sprintf("UPID %d not in missing branch table.", upids[i]))
			}

			branch, exact := slices.BinarySearch(t.Edges, j)
			if !exact {
				branch--
			}
			branches[i] = branch
		}

		data.HI = map[string][]int{"MissingBranch": branches}
		if err := tree.Write(fname, args, data); err != nil {
			return err
		}
	}

	return nil
}

// AI-GENERATED-BEGIN: v=1; task="iterative-missing-branch-finding"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"

// Phil: The basic idea here is to create links to everything that's a host or
// subhalo of something in the missing set. Then you keep iterating until
// you can't find any new branches.

type branchRef struct {
	block, branch int
}

func collectSharedBranches(
	fname string, tree Dataset, nBlocks int,
) (*TreeData, error) {
	// Phil: Grab all the merged /Hosts/MissingID values.
	ids, err := readMissingIDs(fname, tree, nBlocks)
	if err != nil {
		return nil, err
	}

	// Phil: selected is the set of branches that follows the full chain of
	// hosts ans subhaloes in all directions.
	selected := map[branchRef]bool{}

	// Phil: Loop through all the blocks and then interate until convergence in
	// that block.
	if err := scanSharedBranches(fname, tree, nBlocks, ids, selected); err != nil {
		return nil, err
	}

	// Copy to the in-RAM TreeData for our -1 block.
	return copySharedBranches(fname, tree, nBlocks, selected)
}

func readMissingIDs(
	fname string, tree Dataset, nBlocks int,
) (map[int]bool, error) {
	// Phil: this is mostly I/O boiler-plate + adding-to-a-set boiler-plate
	ids := map[int]bool{}
	for block := range nBlocks {
		args := &TreeArgs{Index: block, Names: []string{"/Hosts/MissingID"}}
		data := &TreeData{}
		if err := tree.Read(fname, args, data); err != nil {
			return nil, err
		}
		for _, id := range data.HI["MissingID"] {
			ids[id] = true
		}
	}
	return ids, nil
}

func scanSharedBranches(
	fname string, tree Dataset, nBlocks int,
	seeds map[int]bool, selected map[branchRef]bool,
) error {
	for block := range nBlocks {
		// Phil: I/O boiler-plate
		args := &TreeArgs{Index: block, Names: []string{
			"/Data/id", "/Data/upid", "/Data/desc_id", "/Data/Depth_first_ID",
		}}
		data := &TreeData{}
		if err := tree.Read(fname, args, data); err != nil {
			return err
		}
		id, upid := data.I["id"], data.I["upid"]

		// Phil: find branch edges
		edges := Edges(&Haloes{
			ID: id, DescID: data.I["desc_id"], DFID: data.I["Depth_first_ID"],
		})

		// Phil: starting set of branches to keep an eye on.
		ids := make(map[int]bool, len(seeds))
		for id := range seeds {
			ids[id] = true
		}

		// Phil: Iteratively expand the set of branches in the missing set.
		for {
			added := expandSharedBranches(block, id, upid, edges, ids, selected)
			if added == 0 {
				break
			}
		}
	}
	return nil
}

func expandSharedBranches(
	block int, id, upid, edges []int,
	ids map[int]bool, selected map[branchRef]bool,
) int {
	added := 0
	for branch := 0; branch < len(edges)-1; branch++ {
		ref := branchRef{block: block, branch: branch}
		if selected[ref] {
			continue
		}
		start, end := edges[branch], edges[branch+1]
		for j := start; j < end; j++ {
			if !ids[id[j]] && !ids[upid[j]] {
				continue
			}

			selected[ref] = true
			added++
			for k := start; k < end; k++ {
				ids[id[k]] = true
				if upid[k] != -1 {
					ids[upid[k]] = true
				}
			}
			break
		}
	}
	return added
}

func copySharedBranches(
	fname string, tree Dataset, nBlocks int, selected map[branchRef]bool,
) (*TreeData, error) {
	// Phil: This is basically all I/O boiler-plate

	missing := newTreeData()
	missing.FileName = "Shared block"
	for block := range nBlocks {
		args := &TreeArgs{Index: block, Names: haloTreeArgsNames}
		data := &TreeData{}
		if err := tree.Read(fname, args, data); err != nil {
			return nil, err
		}
		missing.L = data.L
		missing.Mp = data.Mp
		missing.Scale = data.Scale
		missing.NSnap = data.NSnap

		if block == 0 {
			for name := range data.I {
				missing.I[name] = []int{}
			}
			for name := range data.F {
				missing.F[name] = []float64{}
			}
		}

		edges := Edges(newHaloes(data))
		for branch := 0; branch < len(edges)-1; branch++ {
			if selected[branchRef{block: block, branch: branch}] {
				appendTreeData(missing, data, edges[branch], edges[branch+1])
			}
		}
	}

	missing.NHalo = len(missing.I["id"])
	missing.NBranch = len(selected)

	// Phil: make sure there are no missing UPIDs in the -1 block itself
	if unresolved := findMissingUPIDs(missing); len(unresolved) > 0 {
		return nil, util.Errorf("Shared block is missing UPID %d after branch selection.", unresolved[0])
	}
	return missing, nil
}

// AI-GENERATED-END

// Append all elements of src.I and src.F within the range [start:end] to the
// corresponding fields in dst. Fields are created if they do not exist.
func appendTreeData(dst, src *TreeData, start, end int) {
	for name := range src.I {
		dst.I[name] = append(dst.I[name], src.I[name][start:end]...)
	}

	for name := range src.F {
		dst.F[name] = append(dst.F[name], src.F[name][start:end]...)
	}
}

var haloTreeArgsNames = []string{
	"/Data/id", "/Data/desc_id", "/Data/upid", "/Data/Depth_first_ID",
	"/Data/Snap_num", "/Data/mvir", "/Data/x", "/Data/y", "/Data/z",
}

// newHaloes creates a haloes object corresponding to a given TreeData.
// tree must have been read with TreeArgs.Names = haloTreeArgsNames.
func newHaloes(tree *TreeData) *Haloes {
	// TODO validate the correct names of columns earlier in the pipeline,
	// allow them to be passed by config file if needed.

	// Consistent-trees naminch scheme
	// TODO - switch on other pre-baked naming schemes
	return &Haloes{
		L:     tree.L,
		NSnap: tree.NSnap,

		ID:     tree.I["id"],
		DescID: tree.I["desc_id"],
		UPID:   tree.I["upid"],
		DFID:   tree.I["Depth_first_ID"],
		Snap:   tree.I["Snap_num"],
		Mvir:   tree.F["mvir"], // TODO allow user to choose mass definition

		Position: [3][]float64{
			tree.F["x"], tree.F["y"], tree.F["z"],
		},

		IDTable: NewLookupTable(tree.I["id"]),
	}
}

func (stage *AnnotateTree) annotate(check bool, args map[string]string) error {
	_, _ = check, args

	fname := path.Join(stage.Pipe.Dir, "Tree.h5")
	tree, _ := stage.Pipe.GetDataset("Tree")
	nBlocks, err := stage.getNBlocks()
	if err != nil {
		return err
	}

	missing, err := initMissingHostInfo(fname, tree)
	if err != nil {
		return err
	}

	// Parallelisation will go here (once it's written)
	for block := range nBlocks {
		args := &TreeArgs{Index: block, Names: haloTreeArgsNames}
		data := &TreeData{}
		// This can be done in parallel with the right wrappers
		if err := tree.Read(fname, args, data); err != nil {
			return err
		}

		if err := missing.Update(block); err != nil {
			return err
		}
		if err := annotateTree(data, missing); err != nil {
			return err
		}

		// Omit raw fields so they don't get rewritten.
		clear(data.I)
		clear(data.F)

		// This cannot be written in parallel.
		if err := tree.Write(fname, args, data); err != nil {
			return err
		}
	}

	return nil
}

func (stage *AnnotateTree) getNBlocks() (int, error) {
	tree, _ := stage.Pipe.GetDataset("Tree")
	fname := path.Join(stage.Pipe.Dir, "Tree.h5")

	args, data := &TreeArgs{}, &TreeData{}
	if err := tree.Read(fname, args, data); err != nil {
		return 0, err
	} else {
		return data.NBlocks, nil
	}
}

func unique[T cmp.Ordered](x []T) []T {
	set := map[T]bool{}
	for i := range x {
		set[x[i]] = true
	}

	keys := []T{}
	for k := range set {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	return keys
}

func sortInputTree(data *InputTreeData) error {
	// TODO: generalise this and allow the tree to tell you what it is. Pull
	// this error message out of here and into Configure
	dfid, ok := data.I["Depth_first_ID"]
	if !ok {
		return util.Errorf("No column labeled 'Depth_first_ID' found in tree")
	}

	idx := vec.Argsort(dfid)

	n := len(dfid)
	iBuf := make([]int, n)
	for name := range data.I {
		vec.At(data.I[name], idx, iBuf)
		copy(data.I[name], iBuf)
	}

	fBuf := make([]float64, n)
	for name := range data.F {
		vec.At(data.F[name], idx, fBuf)
		copy(data.F[name], fBuf)
	}

	return nil
}

func (stage *AnnotateTree) Help() string {
	panic("NYI")
}

func annotateTree(tree *TreeData, m *MissingHostInfo) error {
	haloes := newHaloes(tree)

	// TODO: tracks name makes no sense
	// TODO: error handling!?!
	t := CalcTracks(haloes, "full", m)
	assignTracksToTree(tree, t, "full")

	return nil
}

// mode can be set to the following:
// - "full": writes all fields
// - "hosts": writes branches and hosts fields
func assignTracksToTree(tree *TreeData, t *Tracks, mode string) {
	switch mode {
	case "full", "hosts":
	default:
		panic(fmt.Sprintf("Unrecognised assignTracksToTree mode, '%s'", mode))
	}

	tree.NSnap = t.MaxSnap + 1
	tree.NHalo = t.NHalo
	tree.NBranch = t.N

	tree.BI["Edges"] = t.Edges

	tree.BB["Error"] = t.Error
	tree.BF["MpeakRaw"] = t.MpeakRaw
	tree.BF["MpeakPre"] = t.MpeakPre
	tree.BF["Minfall"] = t.Minfall

	tree.HI["Edges"] = t.HostEdges
	tree.HI["Branch"] = t.HostBranch
	tree.HI["FirstSnap"] = t.HostFirstSnap
	tree.HI["LastSnap"] = t.HostLastSnap

	// AI-GENERATED-BEGIN: v=1; task="output-branch-missing"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	// Phil: Oops, totally forgot this.
	missing := make([]byte, len(t.BranchMissing))
	for i, isMissing := range t.BranchMissing {
		if isMissing {
			missing[i] = 1
		}
	}
	tree.HB["BranchMissing"] = missing
	// AI-GENERATED-END

	if mode == "hosts" {
		return
	}

	tree.BBF["Offsets"] = t.Offsets
	tree.BBF["Spans"] = t.Spans

	tree.CI["Parents"] = t.Parents
	tree.CI["ParentsEdges"] = t.ParentsEdges
	tree.CI["Children"] = t.Children
}

// Haloes is a collection of raw columns from the tree.dat files.
type Haloes struct {
	L     float64
	NSnap int

	ID, DescID, UPID, DFID, Snap []int

	Position [3][]float64

	Mvir []float64

	IDTable *LookupTable
}

type LookupTable struct {
	Order, SortedIDs []int
}

func NewLookupTable(id []int) *LookupTable {
	order := vec.Argsort(id)
	return &LookupTable{Order: order, SortedIDs: vec.At(id, order)}
}

func (tab LookupTable) Find(id int) (int, bool) {
	i, ok := slices.BinarySearch(tab.SortedIDs, id)
	if !ok {
		return 0, false
	}
	return tab.Order[i], true
}

type Tracks struct {
	N, NHalo, MaxSnap int
	// Haloes are sorted by depth-first ID (DFID). Branches are contiguous in
	// DFID, meaning that all branches are subslices of the global tree. All
	// haloes are members of exactly one branch.

	// The tree information for a branch i is contained in the range
	// [Edges[i]: Edges[i+1]]
	// or
	// [Start[i]: End[i]]
	// The latter arrays are just a utility slicing of the first.
	Edges        []int
	Starts, Ends []int

	IsReal      []bool // Branch forms outside of another halo
	IsDisappear []bool // Branch doesn't make it to final snapshot

	Error []byte // bitwise error flags
	// (Error[i] >> 0) & 1 = !IsReal[i]
	// (Error[i] >> 1) & 1 = IsDisappear[i]
	// (Error[i] >> 2) & 1 = ---
	// (Error[i] >> 3) & 1 = ---
	// (Error[i] >> 4) & 1 = ---
	// (Error[i] >> 5) & 1 = ---
	// (Error[i] >> 6) & 1 = ---
	// (Error[i] >> 7) & 1 = ---

	// All nested slices contain one element for every snapshot where the halo
	// has a UPID != -1. All elements refer to the most massive host.
	HostIdx     [][]int  // Indices of the subhalo's hosts within the tree. Ordered from last-to-first.
	HostSnap    [][]int  // The snapshots of the subhalo's hosts
	HostMissing [][]bool // Host is in a branch missing fromt he current block: index corresponds to index within missing table
	TrackIdx    [][]int  // Indices of the tracks containing each host

	IsReverseMerger [][]bool // "host" later merges into this branch
	IsReverseSub    [][]bool // "host" later becomes a subhalo of the satellite
	// TODO: Add Mpeak-based condition? Part of ReverseSub?
	IsValidHost [][]bool // Combine all previous validity checks.

	// TODO: implement different masses

	// Different measures of peak/infall mass.
	MpeakPre []float64 // Highest Mvir achieved while not a subhalo. -1 if branch always a subhalo.
	MpeakRaw []float64 // Highest Mvir achieved
	Minfall  []float64 // Mvir is the mass at the last snap before a halo became a subhalo for the first time.

	// TODO: make a complementary set of fields for subhaloes. (lower priority)

	// The host information for a branch i is contained in the range
	// [HostEdges[i]: HostEdges[i+1]]
	// or
	// [HostStarts[i]: HostEnds[i]]
	// The latter arrays are just a utility slicing of the first. Merger
	// information is sorted in increasing order by HostFirstSnap
	//
	// This host information is per-host, not per-snapshot like the nested
	// slices.
	HostEdges            []int
	HostStarts, HostEnds []int

	BranchMissing []bool // true if the host is in the missing block, false otherwise
	HostBranch    []int  // The branch index of the host
	HostFirstSnap []int  // The first snapshot when the host was the most-massive host.
	HostLastSnap  []int  // The last snapshot when the host was the most-massive host.

	// Spans and Offsets are a pair of 3*NSnap-length arrays which give the
	// lower corner and width of a peridoic bounding box which
	// contains all the haloes in this block. The bounding box is garuantted to
	// be the smallest possible bounding box when Span < L/2. in all thre
	// dimensions. Offset[3*i + j] is lower corner at snapshot i, dimension d.
	// When the snapshot is empty, Offset and Span are -1.
	Offsets, Spans []float64

	// Children gives the indices of branches that each branch mergers
	// into. If a branch never merges, Children is set to -1. There is at most
	// one child per branch.
	Children []int

	// Parents are all the indices of all the branches which merge into a given
	// branch. Branches can have multiple parents. Parents are
	// in increasing order by snapshot. Parents at the same snapshot are in
	// increasing order by MpeakPre
	Parents, ParentsEdges []int
}

type MissingHostInfo struct {
	fname string
	tree  Dataset

	UPID, Branch []int   // UPIDs and branch indices of missing hosts
	Tracks       *Tracks // Tracks of all missing hosts and all their children

	ReverseSubByBranch map[int][]bool // Keyed by the branch's first halo ID.
}

// AI-GENERATED-BEGIN: v=1; task="cache-shared-host-classifications"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
func cacheReverseSub(data *TreeData, h *Haloes, t *Tracks) {
	// Shared-block branch IDs are first-halo IDs, independent of block indices.
	ids := make([]int, t.N)
	edges := make([]int, t.N+1)
	for i := range t.N {
		ids[i] = h.ID[t.Starts[i]]
		edges[i+1] = edges[i] + len(t.IsReverseSub[i])
	}

	// These offsets describe host observations, not condensed host intervals.
	flags := make([]byte, edges[t.N])
	for i := range t.N {
		for j, flag := range t.IsReverseSub[i] {
			if flag {
				flags[edges[i]+j] = 1
			}
		}
	}
	data.BI["ReverseSubID"] = ids
	data.BI["ReverseSubEdges"] = edges
	data.BB["ReverseSub"] = flags
}

func loadReverseSubCache(data *TreeData) (map[int][]bool, error) {
	ids := data.BI["ReverseSubID"]
	edges := data.BI["ReverseSubEdges"]
	flags := data.BB["ReverseSub"]
	if len(ids) != data.NBranch || len(edges) != len(ids)+1 {
		return nil, util.Errorf("Shared reverse-subhalo cache has inconsistent branch counts.")
	}
	if edges[0] != 0 || edges[len(ids)] != len(flags) {
		return nil, util.Errorf("Shared reverse-subhalo cache has inconsistent flag offsets.")
	}

	cache := make(map[int][]bool, len(ids))
	for i, id := range ids {
		start, end := edges[i], edges[i+1]
		if start < 0 || start > end || end > len(flags) {
			return nil, util.Errorf("Invalid reverse-subhalo offsets [%d, %d) for branch ID %d.", start, end, id)
		}
		if _, exists := cache[id]; exists {
			return nil, util.Errorf("Duplicate branch ID %d in shared reverse-subhalo cache.", id)
		}
		out := make([]bool, end-start)
		for j, flag := range flags[start:end] {
			if flag > 1 {
				return nil, util.Errorf("Invalid reverse-subhalo flag %d for branch ID %d.", flag, id)
			}
			out[j] = flag != 0
		}
		cache[id] = out
	}
	return cache, nil
}

// AI-GENERATED-END

// data must be a *Tree
func initMissingHostInfo(fname string, tree Dataset) (*MissingHostInfo, error) {
	// AI-GENERATED-BEGIN: v=1; task="no-missing-upids"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	data := &TreeData{}
	if err := tree.Read(fname, &TreeArgs{Index: -1}, data); err != nil {
		return nil, err
	}
	if data.NBranch == 0 {
		return &MissingHostInfo{
			fname:  fname,
			tree:   tree,
			Tracks: &Tracks{MaxSnap: data.NSnap - 1},
		}, nil
	}
	// AI-GENERATED-END

	args := &TreeArgs{
		Index: -1,
		Names: []string{
			"/Branches/Edges", "/Branches/Error", "/Branches/MpeakRaw",
			"/Branches/MpeakPre", "/Branches/Minfall", "/Hosts/Edges",
			"/Hosts/Branch", "/Hosts/FirstSnap", "/Hosts/LastSnap",
			"/Hosts/BranchMissing", "/Branches/ReverseSubID",
			"/Branches/ReverseSubEdges", "/Branches/ReverseSub",
		},
	}
	err := tree.Read(fname, args, data)
	if err != nil {
		return nil, err
	}

	t := &Tracks{}

	// TODO: does this actually preserve enough information to compute what
	// CalcTracks needs? I think so? Bot should check.

	t.MaxSnap = data.NSnap - 1
	t.NHalo = data.NHalo
	t.N = data.NBranch

	t.Edges = data.BI["Edges"]

	t.Error = data.BB["Error"]
	t.IsReal, t.IsDisappear = InvertBranchErrorCodes(t)

	t.MpeakRaw = data.BF["MpeakRaw"]
	t.MpeakPre = data.BF["MpeakPre"]
	t.Minfall = data.BF["Minfall"]

	t.HostEdges = data.HI["Edges"]
	t.HostBranch = data.HI["Branch"]
	t.HostFirstSnap = data.HI["FirstSnap"]
	t.HostLastSnap = data.HI["LastSnap"]

	// AI-GENERATED-BEGIN: v=1; task="persist-host-reference-flags"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	missing := data.HB["BranchMissing"]
	t.BranchMissing = make([]bool, len(missing))
	for i := range missing {
		t.BranchMissing[i] = missing[i] != 0
	}
	// AI-GENERATED-END

	// AI-GENERATED-BEGIN: v=1; task="cache-shared-host-classifications"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	reverseSub, err := loadReverseSubCache(data)
	if err != nil {
		return nil, err
	}
	// AI-GENERATED-END
	return &MissingHostInfo{
		fname: fname, tree: tree, Tracks: t,
		ReverseSubByBranch: reverseSub,
	}, nil
}

func (m *MissingHostInfo) Update(block int) error {
	args := &TreeArgs{Index: block, Names: []string{
		"/Hosts/MissingUPID", "/Hosts/MissingBranch",
	}}
	data := &TreeData{}
	if err := m.tree.Read(m.fname, args, data); err != nil {
		return err
	}

	m.Branch, m.UPID = data.HI["MissingBranch"], data.HI["MissingUPID"]

	return nil
}

// mode may be set to:
//   - "full":  (completes full calculation)
//   - "edges": (find branch edges)
//   - "hosts": (complete all host information, but not bounding boxes or
//     connections)
//
// MissingInfo may be nil (e.g., when constructing the missing tracks block
// in the first place.)
func CalcTracks(h *Haloes, mode string, m *MissingHostInfo) *Tracks {
	t := &Tracks{}

	switch mode {
	case "full", "edges", "hosts":
	default:
		panic(fmt.Sprintf("Unrecognised mode for CalcTracks, '%s'", mode))
	}

	// TODO: can be rewritten to avoid excess heap usage. I /think/ this
	// is unneccessary, since this floats a couple numbers per branch and should
	// be small compares to the size of the tree. But should be checked.

	// Header

	t.MaxSnap = h.NSnap - 1
	t.NHalo = len(h.Snap)

	// Branches

	t.Edges = Edges(h)
	t.Starts, t.Ends = t.Edges[:len(t.Edges)-1], t.Edges[1:]

	t.N = len(t.Starts)

	if mode == "edges" {
		return t
	}

	t.IsReal = IsReal(h, t)
	t.IsDisappear = IsDisappear(h, t, t.MaxSnap)
	t.Error = BranchErrorCodes(t)

	// Host information

	t.HostIdx, t.HostSnap, t.HostMissing = FindAllHosts(h, t, m)
	t.TrackIdx = FindTrackIndices(h, t, m)

	t.IsReverseMerger = IsReverseMerger(h, t, m)
	t.IsReverseSub = IsReverseSub(h, t, m)
	t.IsValidHost = IsValidHost(h, t, m)
	t.MpeakRaw, t.MpeakPre, t.Minfall = Mpeak(h, t)

	t.HostEdges, t.HostBranch, t.HostFirstSnap, t.HostLastSnap, t.BranchMissing = HostInfo(t, m)
	t.HostStarts = t.HostEdges[:len(t.HostEdges)-1]
	t.HostEnds = t.HostEdges[1:]

	if mode == "hosts" {
		return t
	}

	// Bounding boxes

	t.Offsets, t.Spans = BoundingBoxes(h, t)

	// Connections

	t.Children = FindDescendantIndices(h, t)
	t.Parents, t.ParentsEdges = Parents(h, t)

	return t
}

// TODO: either remove or normalise this.
func MemoryLog() {
	ms := &runtime.MemStats{}
	runtime.ReadMemStats(ms)
	log.Printf("Allocated: %.1f In Use: %.1f Idle: %.1f\n",
		float64(ms.Alloc)/1e9, float64(ms.HeapInuse)/1e9,
		float64(ms.HeapIdle)/1e9)
}

func Edges(h *Haloes) []int {
	edges := []int{0}
	for i := 0; i < len(h.DFID)-1; i++ {
		if h.DescID[i+1] != h.ID[i] {
			edges = append(edges, i+1)
		}
	}
	edges = append(edges, len(h.DFID))

	return edges
}

func IsReal(h *Haloes, t *Tracks) []bool {
	// Reveiwed
	isReal := make([]bool, t.N)
	for i := range isReal {
		isReal[i] = h.UPID[t.Ends[i]-1] == -1
	}
	return isReal
}

func IsDisappear(h *Haloes, t *Tracks, maxSnap int) []bool {
	// TODO: are these already removed from the consistent-trees output?
	// I think so?
	out := make([]bool, t.N)

	for i := range out {
		out[i] = h.DescID[t.Starts[i]] == -1 &&
			h.Snap[t.Starts[i]] != maxSnap
	}

	return out
}

func BranchErrorCodes(t *Tracks) []byte {
	out := make([]byte, len(t.IsReal))

	for i := range t.IsReal {
		codes := [8]byte{}

		if !t.IsReal[i] {
			codes[0] = 1
		}
		if t.IsDisappear[i] {
			codes[1] = 1
		}

		code := byte(0)
		for j := range codes {
			code = code | (codes[j] << j)
		}

		out[i] = code
	}

	return out
}

func InvertBranchErrorCodes(t *Tracks) (isReal, isDisappear []bool) {
	n := t.N
	isReal, isDisappear = make([]bool, n), make([]bool, n)

	for i := range t.Error {
		isReal[i] = t.Error[i]&0x01 == 0
		isDisappear[i] = t.Error[i]&0x02 != 0
	}

	return isReal, isDisappear
}

// TODO: refactor (robot task). make all usages of track indices check if
// the index is in the missing block or a

func FindAllHosts(h *Haloes, t *Tracks, m *MissingHostInfo) ([][]int, [][]int, [][]bool) {
	// TODO: use a shared backing array for memory efficiency and to make the
	// writing easier
	outIdx, outSnap := make([][]int, t.N), make([][]int, t.N)
	outMissing := make([][]bool, t.N)

	for i := range t.Starts {
		for j := t.Starts[i]; j < t.Ends[i]; j++ {
			if h.UPID[j] != -1 {
				k, ok := h.IDTable.Find(h.UPID[j])
				if ok {
					outIdx[i] = append(outIdx[i], k)
					outSnap[i] = append(outSnap[i], h.Snap[j])
					outMissing[i] = append(outMissing[i], false)
				} else {
					// UPID is missing, must look up in the missing UPID table
					if m == nil {
						panic(fmt.Sprintf("UPID %d is missing from the current block and no missing UPID table is available.", h.UPID[j]))
					}
					l, ok := slices.BinarySearch(m.UPID, h.UPID[j])
					if !ok {
						panic(fmt.Sprintf("UPID %d is missing from both the current block and the missing UPID table.", h.UPID[j]))
					}

					outIdx[i] = append(outIdx[i], l)
					outSnap[i] = append(outSnap[i], h.Snap[j])
					outMissing[i] = append(outMissing[i], true)
				}
			}
		}
	}

	return outIdx, outSnap, outMissing
}

func FindTrackIndices(h *Haloes, t *Tracks, m *MissingHostInfo) [][]int {
	// TODO: rewrite by binary searching on t.Edges?

	trackIdx := make([][]int, t.N)
	// The original version re-used Snap's buffer here, but I think that's
	// playing with fire.
	idxTable := make([]int, len(h.Snap))

	for i := range t.Starts {
		for j := t.Starts[i]; j < t.Ends[i]; j++ {
			idxTable[j] = i
		}
	}

	// TODO: use a single backing array?

	for i := range t.N {
		trackIdx[i] = make([]int, len(t.HostIdx[i]))

		for j := range trackIdx[i] {
			if t.HostMissing[i][j] {
				// Missing host indices are positions in the UPID lookup table.
				trackIdx[i][j] = m.Branch[t.HostIdx[i][j]]
			} else {
				trackIdx[i][j] = idxTable[t.HostIdx[i][j]]
			}
		}
	}

	return trackIdx
}

func FindDescendantIndices(h *Haloes, t *Tracks) []int {
	descIdx := make([]int, t.N)
	// The original version re-used Snap's buffer here, but I think that's
	// playing with fire.
	idxTable := make([]int, len(h.Snap))

	for i := range t.Starts {
		for j := t.Starts[i]; j < t.Ends[i]; j++ {
			idxTable[j] = i
		}
	}

	for i := range t.N {
		descID := h.DescID[t.Starts[i]]
		if descID == -1 {
			descIdx[i] = -1
			continue
		}

		idx, ok := h.IDTable.Find(descID)
		if !ok {
			panic(fmt.Sprintf("Could not find descdant ID, %d for halo %d (index = %d, branch = %d)", descID, h.ID[t.Starts[i]], t.Starts[i], i))
		}
		descIdx[i] = idxTable[idx]
	}

	return descIdx
}

func IsReverseMerger(h *Haloes, t *Tracks, m *MissingHostInfo) [][]bool {
	out := make([][]bool, len(t.HostIdx))

	for i := range out {
		out[i] = make([]bool, len(t.HostIdx[i]))

		minID, maxID := h.DFID[t.Starts[i]], h.DFID[t.Ends[i]-1]
		for j := range t.HostIdx[i] {
			if t.HostMissing[i][j] {
				continue
			}
			start := t.Starts[t.TrackIdx[i][j]]
			// If the descendent is -1, that means this wasn't a merger
			// and we're okay
			if h.DescID[start] != -1 {
				// If the host's descendant has a DFID within this halo's DFID
				// range, that means the "host" merged with the descendant.
				k, ok := h.IDTable.Find(h.DescID[start])
				if !ok {
					// This is a rare edge case that can occur when working on
					// the -1 block in "hosts" mode. The fact that the branch
					// is not present means that it couldn't possibly set
					// out[i][j] = true
					continue
				}
				out[i][j] = h.DFID[k] >= minID && h.DFID[k] <= maxID
			}
		}
	}

	return out
}

func IsReverseSub(h *Haloes, t *Tracks, m *MissingHostInfo) [][]bool {
	// AI-GENERATED-BEGIN: v=1; task="cache-shared-host-classifications"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	out := make([][]bool, t.N)
	for i := range t.N {
		branchID := h.ID[t.Starts[i]]
		if m != nil {
			if flags, ok := m.ReverseSubByBranch[branchID]; ok {
				if len(flags) != len(t.HostIdx[i]) {
					panic(fmt.Sprintf("Cached reverse-subhalo flag count for branch ID %d is %d; want %d.", branchID, len(flags), len(t.HostIdx[i])))
				}
				out[i] = slices.Clone(flags)
				continue
			}
		}
		for _, missing := range t.HostMissing[i] {
			if missing {
				panic(fmt.Sprintf("No cached reverse-subhalo flags for branch ID %d with a shared host.", branchID))
			}
		}
		out[i] = reverseSubLocal(h, t, i)
	}
	return out
	// AI-GENERATED-END
}

// reverseSubLocal performs both passes of the original per-branch calculation.
func reverseSubLocal(h *Haloes, t *Tracks, i int) []bool {
	out := make([]bool, len(t.HostIdx[i]))
	minID, maxID := h.DFID[t.Starts[i]], h.DFID[t.Ends[i]-1]
	for j := range t.HostIdx[i] {
		// Last halo of the host (first in DF order)
		start := t.Starts[t.TrackIdx[i][j]]

		// Loop from last halo of the host to just after this observation.
		for k := start; k < t.HostIdx[i][j]; k++ {
			if h.UPID[k] != -1 {
				l, ok := h.IDTable.Find(h.UPID[k])
				if !ok {
					panic(fmt.Sprintf("Unable to find UPID %d for halo %d", h.UPID[k], k))
				}
				if h.DFID[l] >= minID && h.DFID[l] <= maxID {
					out[j] = true
					break
				}
			}
		}
	}

	// A later normal association with the same host clears an earlier flag.
	for j := range out {
		if out[j] {
			for k := range j {
				if t.TrackIdx[i][j] == t.TrackIdx[i][k] &&
					t.HostMissing[i][j] == t.HostMissing[i][k] && !out[k] {
					out[j] = false
					break
				}
			}
		}
	}
	return out
}

func FindFirstIndex(h *Haloes, i int) int {
	j := i
	for ; j > 0; j-- {
		if h.DescID[j] != h.ID[j-1] {
			return j
		}
	}
	return 0
}

func FindLastIndex(h *Haloes, i int) int {
	j := int(i)
	for ; j < len(h.ID)-1; j++ {
		if h.DescID[j+1] != h.ID[j] {
			return j
		}
	}

	return len(h.ID) - 1
}

func IsValidHost(h *Haloes, t *Tracks, m *MissingHostInfo) [][]bool {
	out := make([][]bool, t.N)
	for i := range out {
		out[i] = make([]bool, len(t.TrackIdx[i]))
		for j := range out[i] {
			k := t.TrackIdx[i][j]
			// AI-GENERATED-BEGIN: v=1; task="cache-shared-host-classifications"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
			host := t
			if t.HostMissing[i][j] {
				host = m.Tracks
			}
			// AI-GENERATED-END
			out[i][j] = host.IsReal[k] && !host.IsDisappear[k] &&
				!t.IsReverseMerger[i][j] && !t.IsReverseSub[i][j]

		}
	}

	return out
}

func Mpeak(h *Haloes, t *Tracks) (mpeakRaw, mpeakPre, minfall []float64) {
	mpeakRaw = make([]float64, t.N)
	mpeakPre = make([]float64, t.N)
	minfall = make([]float64, t.N)

	isSubhalo := make([]bool, t.MaxSnap+1)

	for i := range t.N {
		minfall[i], mpeakPre[i] = -1, -1

		// Flag snapshots where the branch is a bona fide subhalo
		for j := range isSubhalo {
			isSubhalo[j] = false
		}
		for j := range t.HostIdx[i] {
			if t.IsValidHost[i][j] {
				isSubhalo[t.HostSnap[i][j]] = true
			}
		}

		for j := t.Starts[i]; j < t.Ends[i]; j++ {
			// Simple maximum
			if h.Mvir[j] > mpeakRaw[i] {
				mpeakRaw[i] = h.Mvir[j]
			}

			// Maximum if not subahlo
			if !isSubhalo[h.Snap[j]] {
				if h.Mvir[j] > mpeakPre[i] {
					mpeakPre[i] = h.Mvir[j]
				}
			}
		}

		// minfall gets updated until this flips to false
		wasNeverSub := true
		// loop backwards to go forward in time
		for j := t.Ends[i] - 1; j >= t.Starts[i]; j-- {
			if isSubhalo[h.Snap[j]] {
				wasNeverSub = false
			} else if wasNeverSub {
				minfall[i] = h.Mvir[j]
			}
		}

		if wasNeverSub {
			minfall[i] = h.Mvir[t.Starts[i]]
		}
	}

	return mpeakRaw, mpeakPre, minfall
}

func HostInfo(t *Tracks, m *MissingHostInfo) (edges, branch, first, last []int, missing []bool) {
	edges = []int{0}

	for i := range t.TrackIdx {
		hostBranch, hostFirstSnap, hostLastSnap, hostMissing := CondenseHostInfo(
			t.HostSnap[i], t.TrackIdx[i], t.HostMissing[i])

		branch = append(branch, hostBranch...)
		first = append(first, hostFirstSnap...)
		last = append(last, hostLastSnap...)
		missing = append(missing, hostMissing...)
		edges = append(edges, len(branch))
	}

	return edges, branch, first, last, missing
}

func CondenseHostInfo(hostSnap, trackIdx []int, missingTrack []bool) (hostBranch, hostFirstSnap, hostLastSnap []int, hostMissing []bool) {
	// AI-GENERATED-BEGIN: v=1; task="missing-host-ordering"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	// Phil's note: I forgot to account for whether or not the the host was in
	// in the missing pool in my initial implementation.
	idx := make([]int, len(trackIdx))
	for i := range idx {
		idx[i] = i
	}
	slices.SortFunc(idx, func(i, j int) int {
		if missingTrack[i] != missingTrack[j] {
			if missingTrack[i] {
				return 1
			} else {
				return -1
			}
		}
		return cmp.Compare(trackIdx[i], trackIdx[j])
	})

	prevti, prevMissing := -1, false
	// AI-GENERATED-END
	for _, i := range idx {
		ti, mi, snap := trackIdx[i], missingTrack[i], hostSnap[i]

		if prevti == ti && prevMissing == mi {
			last := len(hostFirstSnap) - 1
			if snap > hostLastSnap[last] {
				hostLastSnap[last] = snap
			} else if snap < hostFirstSnap[last] {
				hostFirstSnap[last] = snap
			}
		} else {
			hostBranch = append(hostBranch, ti)
			hostFirstSnap = append(hostFirstSnap, snap)
			hostLastSnap = append(hostLastSnap, snap)
			hostMissing = append(hostMissing, mi)
		}

		prevti, prevMissing = ti, mi
	}

	// Reorder to be increasing by snapshot of first occurance.
	idx = vec.Argsort(hostFirstSnap)
	hostBranch = vec.At(hostBranch, idx)
	hostFirstSnap = vec.At(hostFirstSnap, idx)
	hostLastSnap = vec.At(hostLastSnap, idx)
	hostMissing = vec.At(hostMissing, idx)

	return hostBranch, hostFirstSnap, hostLastSnap, hostMissing
}

func BoundingBoxes(h *Haloes, t *Tracks) (offsets, spans []float64) {

	offsets = make([]float64, 3*(t.MaxSnap+1))
	spans = make([]float64, 3*(t.MaxSnap+1))

	for i := range offsets {
		offsets[i], spans[i] = -1, -1
	}

	for i := range t.N {

		for j := t.Starts[i]; j < t.Ends[i]; j++ {
			snap := h.Snap[j]

			for k := range 3 {
				idx := 3*snap + k

				// This is the first time this snapshot has been encounterd
				if offsets[idx] == -1 {
					offsets[idx] = h.Position[k][j]
					spans[idx] = 0
					continue
				}

				offsets[idx], spans[idx] = UpdatePeriodicBound(
					h.L, offsets[idx], spans[idx], h.Position[k][j],
				)
			}
		}
	}

	return offsets, spans
}

func UpdatePeriodicBound(L, offset, span, x float64) (outOffset, outSpan float64) {
	limit := offset + span
	if limit > L {
		limit -= L
	}

	dx1 := PeriodicDisplacement(L, x, offset)
	dx2 := PeriodicDisplacement(L, x, limit)

	// Point is contained in the range: do nothing.
	if PeriodicContains(L, offset, span, x) {
		return offset, span
	}

	// Technically, this is only optimal if the points have spans less than L/2.
	// The alternative is to sort and search for gaps. That latter approach is
	// exact, but requires allocating an array.

	if dx1 > 0 && dx2 > 0 || dx1 < 0 && dx2 > 0 && dx2 < -dx1 {
		// Closer to the upper edge of the range
		return offset, span + dx2
	} else {
		// Closer to the lower edge of the range. If this is true, dx1 will
		// always need to be negative.
		offset, span = offset+dx1, span-dx1
		if offset < 0 {
			offset += L
		}
		return offset, span
	}
}

// PeriodicDisplacement computes x1-x2 in a periodic box of length L.
func PeriodicDisplacement(L, x1, x2 float64) float64 {
	dx := x1 - x2

	if dx < -L/2 {
		dx += L
	} else if dx > L/2 {
		dx -= L
	}

	return dx
}

func PeriodicContains(L, offset, span, x float64) bool {
	return (x >= offset && x <= offset+span) || x <= offset+span-L
}

func Parents(h *Haloes, t *Tracks) (parents, parentsEdges []int) {
	// TODO: fix this alogithm: this is wasteful of allocations.
	nestedParents := make([][]int, t.N)

	for i := range t.N {
		if t.Children[i] != -1 {
			c := t.Children[i]
			nestedParents[c] = append(nestedParents[c], i)
		}
	}

	// Sort first by snapshot, then by mass.

	for i := range nestedParents {
		slices.SortFunc(nestedParents[i], func(a, b int) int {
			snapA, snapB := h.Snap[t.Starts[a]], h.Snap[t.Starts[b]]
			massA, massB := t.MpeakPre[a], t.MpeakPre[b]
			if snapA == snapB {
				return cmp.Compare(massA, massB)
			} else {
				return cmp.Compare(snapA, snapB)
			}
		})
	}

	// Flatten the parents array
	n := 0
	parentsEdges = make([]int, t.N+1)
	for i := range nestedParents {
		n += len(nestedParents[i])
		parentsEdges[i+1] = n
	}

	parents = make([]int, n)
	for i := range nestedParents {
		copy(parents[parentsEdges[i]:parentsEdges[i+1]], nestedParents[i])
	}

	return parents, parentsEdges
}
