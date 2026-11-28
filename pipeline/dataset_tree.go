package pipeline

import (
	"fmt"
	"sort"
	"strings"

	"github.com/phil-mansfield/chimera/hdf5"
	"github.com/phil-mansfield/chimera/util"
)

type Tree struct {
	BaseDataset
}

var _ Dataset = &Tree{}

type TreeArgs struct {
	Overwrite bool

	Index int
	// Names are HDF5 paths without the index, e.g., /Data/mvir.
	Names []string
}

type TreeData struct {
	FileName string

	L, Mp float64
	Scale []float64

	NBlocks, NSnap, NHalo, NBranch int

	// Data/ floats and ints
	F map[string][]float64
	I map[string][]int
	// Branches/ floats and ints
	BF map[string][]float64
	BI map[string][]int
	BB map[string][]byte
	// Hosts/ floats, ints, and bytes
	HF map[string][]float64
	HI map[string][]int
	HB map[string][]byte
	// BoundingBoxes/ floats and ints
	BBI map[string][]int
	BBF map[string][]float64
	// Connections/ floats and ints
	CI map[string][]int
	CF map[string][]float64
}

func newTreeData() *TreeData {
	return &TreeData{
		F: map[string][]float64{}, I: map[string][]int{},
		BF: map[string][]float64{}, BI: map[string][]int{},
		BB: map[string][]byte{},
		HF: map[string][]float64{}, HI: map[string][]int{},
		HB:  map[string][]byte{},
		BBF: map[string][]float64{}, BBI: map[string][]int{},
		CF: map[string][]float64{}, CI: map[string][]int{},
	}
}

func (dset *Tree) Init(pipe *Pipeline) {
	dset.BaseDataset = BaseDataset{
		Pipeline: pipe,
		DsetName: "Tree",
		Dep:      "AnnotateTree",
	}
}

func (dset *Tree) Configure(cfg *ConfigData) error {
	return nil
}

func (stage *Tree) Read(fname string, genArgs, genData any) error {
	args, ok := genArgs.(*TreeArgs)
	if !ok {
		return util.Errorf("Tree.Read argument genArgs must be of type *TreeArgs")
	}
	data, ok := genData.(*TreeData)
	if !ok {
		return util.Errorf("Tree.Read argument genData must be of type *TreeData")
	}
	*data = *newTreeData()

	f, err := hdf5.Open(fname, "r")
	if err != nil {
		return err
	}
	defer f.Close()

	hdr := fmt.Sprintf("Header/%d", args.Index)

	f.GetAttr("Header", "NBlocks", &data.NBlocks)
	f.GetAttr(hdr, "NSnap", &data.NSnap)
	f.GetAttr(hdr, "NHalo", &data.NHalo)
	f.GetAttr(hdr, "NBranch", &data.NBranch)
	f.GetAttr(hdr, "L", &data.L)
	f.GetAttr(hdr, "Mp", &data.Mp)
	n, _ := f.AttrDim(hdr, "Scale")
	data.Scale = make([]float64, n[0])
	f.GetAttr(hdr, "Scale", data.Scale)
	f.GetAttr(hdr, "FileName", &data.FileName)

	for _, name := range args.Names {
		tok := strings.Split(name, "/")
		if len(tok) != 3 || tok[0] != "" {
			return fmt.Errorf("Names argument %s must be of the form /<Group name>/<Dset name>", name)
		}
		grp, dset := tok[1], tok[2]
		idxName := fmt.Sprintf("/%s/%d/%s", grp, args.Index, dset)

		var (
			I map[string][]int
			F map[string][]float64
			B map[string][]byte
		)
		// It was a stupid decision to structure things like this.
		switch grp {
		case "Header":
			return fmt.Errorf("Header filed are read automatically by Tree.Read and should not be passed as an argument to Tree.Read.")
		case "Branches":
			I, F, B = data.BI, data.BF, data.BB
		case "Data":
			I, F = data.I, data.F
		case "Hosts":
			I, F, B = data.HI, data.HF, data.HB
		case "BoundingBoxes":
			I, F = data.BBI, data.BBF
		case "Connections":
			I, F = data.CI, data.CF
		default:
			return fmt.Errorf("The group %s is not in Tree.h5", grp)
		}

		n, _ := f.Dim(idxName)
		switch typ, _ := f.Type(idxName); typ {
		case "[]int64":
			I[dset] = make([]int, n[0])
			f.Get(idxName, I[dset])
		case "[]float64":
			F[dset] = make([]float64, n[0])
			f.Get(idxName, F[dset])
		case "[]byte":
			// AI-GENERATED-BEGIN: v=1; task="read-tree-byte-fields"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
			if B == nil {
				return fmt.Errorf("Byte dataset %s is not supported in group %s.", dset, grp)
			}
			// AI-GENERATED-END
			B[dset] = make([]byte, n[0])
			f.Get(idxName, B[dset])
		default:
			return fmt.Errorf("Unsupported dataset type %s for %s in %s.", typ, dset, fname)
		}
	}

	return nil
}

func (stage *Tree) Write(fname string, genArgs, genData any) error {
	args, ok := genArgs.(*TreeArgs)
	if !ok {
		return util.Errorf("Tree.Write argument genArgs must be of type *TreeArgs")
	}
	data, ok := genData.(*TreeData)
	if !ok {
		return util.Errorf("Tree.Write argument genData must be of type *TreeData")
	}

	var (
		f   *hdf5.File
		err error
	)
	mode := "rw"
	if args.Overwrite {
		mode = "w+"
	}

	if f, err = hdf5.Open(fname, mode); err != nil {
		return err
	}
	defer f.Close()

	if !f.HasGroup("Header") {
		f.Group("Header")
		f.Group("Branches")
		f.Group("Hosts")
		f.Group("Data")
		f.Group("BoundingBoxes")
		f.Group("Connections")
	}

	hdr := fmt.Sprintf("Header/%d", args.Index)
	brn := fmt.Sprintf("Branches/%d", args.Index)
	grp := fmt.Sprintf("Data/%d", args.Index)
	hst := fmt.Sprintf("Hosts/%d", args.Index)
	bbox := fmt.Sprintf("BoundingBoxes/%d", args.Index)
	conn := fmt.Sprintf("Connections/%d", args.Index)

	if !f.HasGroup(hdr) {
		f.Group(hdr)
		f.Group(brn)
		f.Group(grp)
		f.Group(hst)
		f.Group(bbox)
		f.Group(conn)
	}

	updateNBlocks(f, args.Index+1)

	names, types := treeInfoStrings(data)

	if !f.HasAttr(hdr, "Names") {
		f.Attr(hdr, "Names", &names)
		f.Attr(hdr, "Types", &types)
		f.Attr(hdr, "NSnap", &data.NSnap)
		f.Attr(hdr, "NHalo", &data.NHalo)
		f.Attr(hdr, "L", &data.L)
		f.Attr(hdr, "Mp", &data.Mp)
		f.Attr(hdr, "Scale", data.Scale)
		f.Attr(hdr, "FileName", &data.FileName)
	}
	f.Attr(hdr, "NBranch", &data.NBranch)

	// I could make this more elegant...

	for name, x := range data.I {
		f.Dset(grp+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.F {
		f.Dset(grp+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.BI {
		f.Dset(brn+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.BF {
		f.Dset(brn+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.BB {
		f.Dset(brn+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.HI {
		f.Dset(hst+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.HF {
		f.Dset(hst+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.HB {
		f.Dset(hst+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.BBI {
		f.Dset(bbox+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.BBF {
		f.Dset(bbox+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.CI {
		f.Dset(conn+"/"+name, x, []int{len(x)})
	}

	for name, x := range data.CF {
		f.Dset(conn+"/"+name, x, []int{len(x)})
	}

	return nil
}

func updateNBlocks(f *hdf5.File, nBlocks int) {
	if !f.HasAttr("Header", "NBlocks") {
		f.Attr("Header", "NBlocks", &nBlocks)
	} else {
		n := 0
		f.GetAttr("Header", "NBlocks", &n)
		if nBlocks > n {
			f.Attr("Header", "NBlocks", &nBlocks)
		}
	}
}

// treeInfoStrings returns the names and types of the /Data/ fields separated
// by semicolons, the format expected by /Header/Names and /Header/Types. Names
// are sorted alphabetically.
func treeInfoStrings(data *TreeData) (nameStr, typeStr string) {
	n := len(data.F) + len(data.I)
	types, names := make([]string, 0, n), make([]string, 0, n)

	for name := range data.F {
		types, names = append(types, "float64"), append(names, name)
	}
	for name := range data.I {
		types, names = append(types, "int64"), append(names, name)
	}

	pairs := nameTypePairs{names: names, types: types}
	sort.Sort(pairs)

	return strings.Join(names, ";"), strings.Join(types, ";")
}

// Unfortunately, my argsort implementation doesn't handle strings
type nameTypePairs struct {
	names, types []string
}

func (nt nameTypePairs) Len() int { return len(nt.names) }

func (nt nameTypePairs) Less(i, j int) bool { return nt.names[i] < nt.names[j] }

func (nt nameTypePairs) Swap(i, j int) {
	nt.names[i], nt.names[j] = nt.names[j], nt.names[i]
	nt.types[i], nt.types[j] = nt.types[j], nt.types[i]
}
