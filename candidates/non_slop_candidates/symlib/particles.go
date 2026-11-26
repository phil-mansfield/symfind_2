package symlib

// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
)

// Particle metadata is owned by one Particles instance and immutable after
// construction. Decoding buffers, file handles, and RNGs belong to each call.
type particleData struct {
	dir         string
	scale       []float64
	host        []rawHalo
	h100        float64
	keep        []int
	tags        []particleTags
	fileIndex   []int32
	nFiles      int
	lookupOwner []int16
	lookupIndex []int32
}

type particleTags struct {
	id      []int32
	snap    []int16
	flag    []uint8
	nSmooth int
}

func loadParticles(dir string) *particleData {
	cat := readCatalogue(dir)
	p := &particleData{dir: dir, scale: ScaleFactors(dir),
		host: cat.rows[0], keep: cat.keep}
	Param(dir, "h100", &p.h100)
	sizes, n0 := readParticleHeader(p, len(cat.rows))
	for file := range p.nFiles {
		readTagFile(p, sizes, n0, file)
	}
	r := openDisk(filepath.Join(dir, "particles", "tags.lookup_table.dat"))
	defer r.close()
	n := readInt(r)
	p.lookupOwner = readValues[int16](r, n)
	p.lookupIndex = readValues[int32](r, n)
	for _, tag := range p.tags {
		for _, id := range tag.id {
			p.owner(int64(id)) // Validate only IDs that actually occur in tags.
		}
	}
	return p
}

func readParticleHeader(p *particleData, wantHaloes int) ([]int32, []int32) {
	r := openDisk(filepath.Join(p.dir, "particles", "particle_header.dat"))
	defer r.close()
	p.nFiles = readInt(r)
	nHalo, nParticle := readInt(r), readInt(r)
	if p.nFiles <= 0 || nHalo != wantHaloes || nParticle < 0 {
		panic("particle and catalogue headers disagree")
	}
	readValues[int32](r, p.nFiles) // file_lengths
	readValues[int32](r, nHalo)    // offsets, unused by Python's tag reader
	sizes := readValues[int32](r, nHalo)
	p.fileIndex = readValues[int32](r, nHalo)
	n0 := readValues[int32](r, nHalo)
	p.tags = make([]particleTags, nHalo)
	for _, file := range p.fileIndex {
		if file < 0 || int(file) >= p.nFiles {
			panic("particle file index outside header")
		}
	}
	return sizes, n0
}

func readTagFile(p *particleData, sizes, n0 []int32, file int) {
	r := openDisk(filepath.Join(p.dir, "particles", fmt.Sprintf("tags.%d.dat", file)))
	defer r.close()
	for i := range p.tags {
		if int(p.fileIndex[i]) != file {
			continue
		}
		n := int(sizes[i])
		tag := &p.tags[i]
		tag.id = readValues[int32](r, n)
		tag.snap = readValues[int16](r, n)
		tag.flag = readValues[uint8](r, n)
		for _, flag := range tag.flag {
			if flag == 0 {
				tag.nSmooth++
			}
		}
		if tag.nSmooth != int(n0[i]) {
			panic("smooth particle count differs from particle header")
		}
	}
}

func (p *particleData) owner(id int64) (int, int) {
	if id <= 0 || id > int64(len(p.lookupOwner)) {
		panic(fmt.Sprintf("particle ID %d outside lookup table", id))
	}
	owner, index := int(p.lookupOwner[id-1]), int(p.lookupIndex[id-1])
	if owner < 0 || owner >= len(p.tags) || index < 0 || index >= p.tags[owner].nSmooth {
		panic(fmt.Sprintf("invalid lookup for particle ID %d", id))
	}
	return owner, index
}

func selectedTag(tag particleTags, i, snap int, mode string) bool {
	switch mode {
	case "current":
		return int(tag.snap[i]) <= snap
	case "smooth", "stars":
		return tag.flag[i] == 0
	default:
		return true
	}
}

func (p *particleData) counts(snap, halo int, mode string) []int {
	out := make([]int, len(p.keep))
	for i, raw := range p.keep {
		if halo != -1 && halo != i {
			out[i] = -1
			continue
		}
		tag := p.tags[raw]
		for j := range tag.id {
			if selectedTag(tag, j, snap, mode) {
				out[i]++
			}
		}
	}
	return out
}

// Offsets are recomputed from immutable accretion tags, never cached.
func (p *particleData) blockLayout(snap int) ([]int64, []int) {
	offsets := make([]int64, len(p.tags))
	counts := make([]int, len(p.tags))
	for file := range p.nFiles {
		offset := int64(4)
		for i, tag := range p.tags {
			if int(p.fileIndex[i]) != file {
				continue
			}
			offsets[i] = offset
			for j, flag := range tag.flag {
				if flag == 0 && int(tag.snap[j]) <= snap {
					counts[i]++
				}
			}
			if counts[i] != 0 {
				offset += 32 + 6*int64(counts[i])
			}
		}
	}
	return offsets, counts
}

func (p *particleData) factor(snap int, field string) float64 {
	if field == "x" {
		return p.scale[snap] * 1000 / p.h100
	}
	return math.Sqrt(p.scale[snap])
}

func (p *particleData) vectorPath(snap, file int, field string) string {
	return filepath.Join(p.dir, "particles", fmt.Sprintf("snap_%03d", snap),
		fmt.Sprintf("%s.%d.dat", field, file))
}

func blockHeader(r *diskReader, offset int64, want int) ([3]float32, [3]float32) {
	r.seek(offset)
	if got := readLong(r); got != want {
		panic(fmt.Sprintf("particle block in %s has %d particles, want %d",
			r.f.Name(), got, want))
	}
	lo := readValues[[3]float32](r, 1)[0]
	hi := readValues[[3]float32](r, 1)[0]
	return lo, hi
}

// Only source owners needed by the selected output are decoded. Source
// blocks from filtered haloes still participate in particle lookup.
func (p *particleData) vectors(snap int, field string, needed []bool,
	rng *rand.Rand) [][][3]float64 {
	offsets, counts := p.blockLayout(snap)
	out := make([][][3]float64, len(p.tags))
	for file := range p.nFiles {
		readVectorFile(p, snap, file, field, needed, offsets, counts, rng, out)
	}
	return out
}

func readVectorFile(p *particleData, snap, file int, field string,
	needed []bool, offsets []int64, counts []int, rng *rand.Rand,
	out [][][3]float64) {
	var r *diskReader
	defer func() {
		if r != nil {
			r.close()
		}
	}()
	for i, tag := range p.tags {
		if !needed[i] || int(p.fileIndex[i]) != file {
			continue
		}
		out[i] = make([][3]float64, tag.nSmooth)
		if counts[i] == 0 {
			// Python's all/current assembly leaves entirely absent owners at
			// zero in code units. Smooth reads handle this as NaN separately.
			continue
		}
		if r == nil {
			r = openDisk(p.vectorPath(snap, file, field))
			if readInt(r) != 0 {
				panic("not a particle vector file: " + r.f.Name())
			}
		}
		lo, hi := blockHeader(r, offsets[i], counts[i])
		q := readValues[uint16](r, 3*counts[i])
		index, stored := 0, 0
		for j, flag := range tag.flag {
			if flag != 0 {
				continue
			}
			for d := range 3 {
				out[i][index][d] = math.NaN()
				if int(tag.snap[j]) <= snap {
					step := (float64(hi[d]) - float64(lo[d])) / 65535
					out[i][index][d] = float64(lo[d]) +
						(float64(q[3*stored+d])+rng.Float64())*step
				}
			}
			if int(tag.snap[j]) <= snap {
				stored++
			}
			index++
		}
	}
}

func (p *particleData) energy(snap, halo int) [][]float32 {
	path := filepath.Join(p.dir, "particles", fmt.Sprintf("snap_%03d", snap), "E.dat")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		panic(err)
	}
	r := openDisk(path)
	defer r.close()
	counts := p.counts(snap, -1, "current")
	out := make([][]float32, len(p.keep))
	var total int64
	for _, count := range counts {
		total += int64(count)
	}
	if total != r.size/4 || r.size%4 != 0 {
		panic("energy file length does not match current particles: " + path)
	}
	offset := int64(0)
	for i, raw := range p.keep {
		start := offset
		offset += 4 * int64(counts[i])
		if halo != -1 && halo != i {
			continue
		}
		r.seek(start)
		values := readValues[float32](r, counts[i])
		out[i] = make([]float32, len(p.tags[raw].id))
		index := 0
		for j, accretion := range p.tags[raw].snap {
			if int(accretion) <= snap {
				out[i][j] = values[index]
				index++
			}
		}
	}
	return out
}

func (p *particleData) read(snap, halo int, mode string, buf [][][]Part) [][]Part {
	validateSelection(snap, halo, len(p.scale), len(p.keep), mode)
	rows := resizeRows(buf, p.counts(snap, halo, mode))
	needed := make([]bool, len(p.tags))
	for i, raw := range p.keep {
		if rows[i] == nil {
			continue
		}
		for j, id := range p.tags[raw].id {
			if selectedTag(p.tags[raw], j, snap, mode) {
				owner, _ := p.owner(int64(id))
				needed[owner] = true
			}
		}
	}
	rng := rand.New(rand.NewPCG(1, 0))
	x := p.vectors(snap, "x", needed, rng)
	v := p.vectors(snap, "v", needed, rng)
	energy := p.energy(snap, halo)
	_, counts := p.blockLayout(snap)
	for i, raw := range p.keep {
		if rows[i] == nil {
			continue
		}
		index := 0
		tag := p.tags[raw]
		for j, id := range tag.id {
			if !selectedTag(tag, j, snap, mode) {
				continue
			}
			out := &rows[i][index]
			*out = Part{E: float32(math.NaN())}
			out.SetID(uint64(id))
			out.SetOk(int(tag.snap[j]) <= snap)
			out.SetSmooth(tag.flag[j] == 0)
			owner, source := p.owner(int64(id))
			for d := range 3 {
				out.X[d] = float32((x[owner][source][d] - float64(p.host[snap].x[d])) * p.factor(snap, "x"))
				out.V[d] = float32(v[owner][source][d]*p.factor(snap, "v") - float64(p.host[snap].v[d]))
				if (mode == "smooth" || mode == "stars") && counts[owner] == 0 {
					out.X[d], out.V[d] = float32(math.NaN()), float32(math.NaN())
				}
			}
			if energy != nil {
				out.E = energy[i][j]
			}
			index++
		}
	}
	return rows
}

func (p *particleData) cores(snap, halo int, mode string, buf [][][]int) [][]int {
	if mode != "current" {
		snap = 0
	}
	validateSelection(snap, halo, len(p.scale), len(p.keep), mode)
	r := openDisk(filepath.Join(p.dir, "halos", "infall_cores.dat"))
	defer r.close()
	nHalo, nCore := readLong(r), readLong(r)
	if nHalo != len(p.tags) || nCore > int(^uint(0)>>1)/max(1, nHalo) {
		panic("infall core dimensions differ from particle header")
	}
	indices := readValues[int32](r, nHalo*nCore)
	counts := make([]int, len(p.keep))
	for i := range counts {
		counts[i] = -1
		if i != 0 && (halo == -1 || halo == i) {
			counts[i] = nCore
		}
	}
	out := resizeRows(buf, counts)
	for i, raw := range p.keep {
		if out[i] == nil {
			continue
		}
		tag := p.tags[raw]
		remap := make([]int, len(tag.id))
		index := 0
		for j := range remap {
			remap[j] = -1
			if selectedTag(tag, j, snap, mode) {
				remap[j] = index
				index++
			}
		}
		for j := range out[i] {
			original := int(indices[raw*nCore+j])
			out[i][j] = -1
			if original >= 0 {
				if original >= len(remap) {
					panic("infall core index outside particle tags")
				}
				out[i][j] = remap[original]
			}
		}
	}
	return out
}

func (p *particleData) accuracy(snap, halo int, field string,
	buf [][][3]float32) [][3]float32 {
	validateSelection(snap, halo, len(p.scale), len(p.keep), "all")
	if field != "x" && field != "v" {
		panic("accuracy field must be x or v")
	}
	out := resize(buf, len(p.keep))
	offsets, counts := p.blockLayout(snap)
	for i := range out {
		out[i] = [3]float32{float32(math.NaN()), float32(math.NaN()), float32(math.NaN())}
	}
	for i, raw := range p.keep {
		if (halo != -1 && halo != i) || counts[raw] == 0 {
			continue
		}
		readAccuracy(p, snap, raw, field, offsets[raw], counts[raw], &out[i])
	}
	return out
}

func readAccuracy(p *particleData, snap, raw int, field string,
	offset int64, count int, out *[3]float32) {
	r := openDisk(p.vectorPath(snap, int(p.fileIndex[raw]), field))
	defer r.close()
	if readInt(r) != 0 {
		panic("not a particle vector file: " + r.f.Name())
	}
	lo, hi := blockHeader(r, offset, count)
	for d := range out {
		out[d] = float32((float64(hi[d]) - float64(lo[d])) / 65535 * p.factor(snap, field))
	}
}

// AI-GENERATED-END
