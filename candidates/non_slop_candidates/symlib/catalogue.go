package symlib

// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"fmt"
	"math"
	"os"
	"path/filepath"
)

type rawHalo struct {
	x, v          [3]float32
	m, vmax, rvir float32
}

type catalogue struct {
	rows    [][]rawHalo
	history []History
	keep    []int
}

func readCatalogue(dir string) catalogue {
	r := openDisk(filepath.Join(dir, "halos", "subhalos.dat"))
	defer r.close()
	nSnap, nHalo := readInt(r), readInt(r)
	if nSnap <= 0 || nHalo <= 0 || int64(nSnap)*int64(nHalo) > r.size/40 {
		panic("invalid subhalo catalogue dimensions")
	}
	branches := readValues[int32](r, nHalo)
	rows := make([][]rawHalo, nHalo)
	for i := range rows {
		rows[i] = make([]rawHalo, nSnap)
	}
	a := ScaleFactors(dir)
	if len(a) != nSnap {
		panic("catalogue and scale-factor snapshot counts differ")
	}
	var omega float64
	Param(dir, "Om0", &omega)
	for i := range rows {
		mass := readValues[float32](r, nSnap)
		for snap, m := range mass {
			rows[i][snap].m = m
			rows[i][snap].rvir = virialRadius(float64(m), a[snap], omega)
		}
	}
	for i := range rows {
		values := readValues[float32](r, nSnap)
		for snap, value := range values {
			rows[i][snap].vmax = value
		}
	}
	// rvmax and Rockstar IDs are not exposed by the Go interface.
	r.skip(int64(nHalo) * int64(nSnap) * 8)
	for i := range rows {
		values := readValues[[3]float32](r, nSnap)
		for snap, value := range values {
			rows[i][snap].x = value
		}
	}
	for i := range rows {
		values := readValues[[3]float32](r, nSnap)
		for snap, value := range values {
			rows[i][snap].v = value
		}
	}
	history := readHistories(dir, rows, branches)
	keep := make([]int, 0, nHalo)
	for i := range history {
		if history[i].Flags&HistoryFlagFalseSelection == 0 {
			keep = append(keep, i)
		}
	}
	return catalogue{rows: rows, history: history, keep: keep}
}

// Port of Python mvir_to_rvir, solely for reconstructing merger histories.
// The float32 result matches the intermediate SUBHALO_DTYPE field.
func virialRadius(m, a, omega float64) float32 {
	e2 := omega/(a*a*a) + 1 - omega
	x := omega/(a*a*a)/e2 - 1
	delta := 18*math.Pi*math.Pi + 82*x - 39*x*x
	rho := 2.77519737e11 * e2 * delta
	return float32(math.Pow(max(0, m)/(rho*4*math.Pi/3), 1.0/3) / a)
}

func readHistories(dir string, rows [][]rawHalo, branches []int32) []History {
	r := openDisk(filepath.Join(dir, "halos", "tree_header.dat"))
	defer r.close()
	n := readInt(r)
	readInt(r) // central branch index, unused by the Python history reader.
	edges := readValues[int32](r, n+1)
	real := readValues[uint8](r, n)
	disappear := readValues[uint8](r, n)
	mainSub := readValues[uint8](r, n)
	r.skip(int64(n) * 4) // preprocess, not exposed by History.
	infall := readValues[int32](r, n)
	var mp, h100 float64
	Param(dir, "mp", &mp)
	Param(dir, "h100", &h100)
	out := make([]History, len(rows))
	for i, row := range rows {
		b := int(branches[i])
		if b < 0 || b >= n {
			panic("branch index outside tree header")
		}
		h := &out[i]
		h.Start, h.End, h.BranchIndex = int(edges[b]), int(edges[b+1]), b
		h.InfallSnap = int(infall[b])
		if real[b] != 0 {
			h.Flags |= HistoryFlagIsReal
		}
		if disappear[b] != 0 {
			h.Flags |= HistoryFlagIsDisappear
		}
		if mainSub[b] != 0 {
			h.Flags |= HistoryFlagIsMainSub
		}
		var peak, vpeak float32
		for _, halo := range row {
			if halo.m > 0 {
				peak = max(peak, halo.m)
				vpeak = max(vpeak, halo.vmax)
			}
		}
		h.Mpeak = float64(float32(float64(peak) / h100))
		h.Vpeak = float64(vpeak)
		if i == 0 {
			h.MpeakPre = h.Mpeak
			continue
		}
		merger := -1
		for snap, halo := range row {
			host := rows[0][snap]
			if halo.m <= 0 || host.m <= 0 {
				continue
			}
			// Python computes these array operations in float32.
			var d2 float32
			for d := range 3 {
				dx := host.x[d] - halo.x[d]
				d2 += dx * dx
			}
			if float32(math.Sqrt(float64(d2))) < host.rvir {
				merger = snap
				break
			}
		}
		// Python evaluates the ratio before replacing a missing merger index.
		ratioSnap := merger
		if ratioSnap == -1 {
			ratioSnap = len(row) - 1
		}
		h.HostInfallRatio = float64(row[ratioSnap].m / rows[0][ratioSnap].m)
		h.HostInfallSnap = merger
		if h.HostInfallSnap == -1 {
			h.HostInfallSnap = h.InfallSnap
		}
		if h.InfallSnap == -1 {
			h.InfallSnap = merger
		}
		h.InfallSnap = min(h.HostInfallSnap, h.InfallSnap)
		end := h.InfallSnap + 1
		if end < 0 || end > len(row) {
			panic("infall snapshot outside catalogue")
		}
		var pre float32
		for _, halo := range row[:end] {
			pre = max(pre, halo.m)
		}
		h.MpeakPre = float64(float32(float64(pre) / h100))
		if float64(pre) < 300*mp {
			h.Flags |= HistoryFlagFalseSelection
		}
	}
	path := filepath.Join(dir, "convergence_limits.dat")
	if _, err := os.Stat(path); err == nil {
		readDisruption(path, out)
	} else if !os.IsNotExist(err) {
		panic(err)
	}
	return out
}

func readDisruption(path string, history []History) {
	r := openDisk(path)
	defer r.close()
	n := readLong(r)
	r.skip(int64(n) * 4 * 4)
	disrupt := readValues[int32](r, n)
	index := 0
	for i := range history {
		if history[i].Flags&HistoryFlagFalseSelection == 0 {
			if index >= n {
				panic("convergence history count mismatch")
			}
			history[i].DisruptSnap = int(disrupt[index])
			index++
		}
	}
	if index != n {
		panic("convergence history count mismatch")
	}
}

type coreCatalogue struct {
	x, v                             [][3]float32
	r50, r50RS, m                    []float32
	ok, okRS, isErr, isErrRS, interp []uint8
}

func readCores(dir string, nHalo, nSnap int, required bool) *coreCatalogue {
	var path string
	for _, suffix := range []string{"fid4", "fid3"} {
		candidate := filepath.Join(dir, "halos", "cores_"+suffix+".dat")
		if _, err := os.Stat(candidate); err == nil {
			path = candidate
			break
		} else if !os.IsNotExist(err) {
			panic(err)
		}
	}
	if path == "" {
		if required {
			panic("no fid4 or fid3 Symfind catalogue in " + dir)
		}
		return nil
	}
	r := openDisk(path)
	defer r.close()
	if readLong(r) != nHalo || readLong(r) != nSnap {
		panic("core and Rockstar catalogue dimensions differ")
	}
	n := nHalo * nSnap
	c := &coreCatalogue{}
	c.x, c.v = readValues[[3]float32](r, n), readValues[[3]float32](r, n)
	r.skip(int64(n) * 4) // r_tidal
	c.r50, c.r50RS = readValues[float32](r, n), readValues[float32](r, n)
	r.skip(int64(n) * 8) // m_tidal, m_tidal_bound
	c.m = readValues[float32](r, n)
	r.skip(int64(n) * 16) // vmax, f_core, f_core_rs, d_core_mbp
	c.ok, c.okRS = readValues[uint8](r, n), readValues[uint8](r, n)
	c.isErr, c.isErrRS = readValues[uint8](r, n), readValues[uint8](r, n)
	c.interp = readValues[uint8](r, n)
	return c
}

func catalogueHalo(raw rawHalo, host rawHalo, a, h100 float64) Halo {
	h := Halo{M: float64(float32(float64(raw.m) / h100)), Ok: raw.m > 0,
		R50: math.NaN()}
	for d := range 3 {
		h.X[d] = float64(float32(float64(raw.x[d]-host.x[d]) * 1000 * a / h100))
		h.V[d] = float64(raw.v[d] - host.v[d])
	}
	return h
}

func loadHaloes(dir, finder string) ([][]Halo, []History) {
	if finder != "RCT" && finder != "Symfind-1" {
		panic("unknown halo finder: " + finder)
	}
	cat := readCatalogue(dir)
	nSnap := len(cat.rows[0])
	cores := readCores(dir, len(cat.rows), nSnap, finder == "Symfind-1")
	a := ScaleFactors(dir)
	var h100 float64
	Param(dir, "h100", &h100)
	rows := make([][]Halo, len(cat.keep))
	history := make([]History, len(cat.keep))
	for i, rawIndex := range cat.keep {
		rows[i] = make([]Halo, nSnap)
		history[i] = cat.history[rawIndex]
		for snap, raw := range cat.rows[rawIndex] {
			h := catalogueHalo(raw, cat.rows[0][snap], a[snap], h100)
			j := rawIndex*nSnap + snap
			if finder == "Symfind-1" {
				h.Ok = cores.ok[j] != 0
				h.M, h.R50 = float64(cores.m[j]), float64(cores.r50[j])
				for d := range 3 {
					h.X[d], h.V[d] = float64(cores.x[j][d]), float64(cores.v[j][d])
				}
				if cores.isErr[j] != 0 {
					h.Flags |= HaloFlagIsErr
				}
				if cores.interp[j] != 0 {
					h.Flags |= HaloFlagInterp
				}
			} else if cores != nil && cores.ok[j] != 0 {
				if cores.isErrRS[j] != 0 {
					h.Flags |= HaloFlagIsErr
				} else {
					h.R50 = float64(cores.r50RS[j])
				}
			}
			if !h.Ok {
				h.M, h.R50, h.Flags = math.NaN(), math.NaN(), 0
				for d := range 3 {
					h.X[d], h.V[d] = math.NaN(), math.NaN()
				}
			}
			rows[i][snap] = h
		}
	}
	return rows, history
}

func validateSelection(snap, halo, nSnap, nHalo int, mode string) {
	if halo < -1 || halo >= nHalo {
		panic(fmt.Sprintf("halo index %d outside [0,%d)", halo, nHalo))
	}
	if snap < 0 || snap >= nSnap {
		panic(fmt.Sprintf("snapshot %d outside [0,%d)", snap, nSnap))
	}
	switch mode {
	case "all", "current", "smooth", "stars":
	default:
		panic("unknown particle mode: " + mode)
	}
}

// AI-GENERATED-END
