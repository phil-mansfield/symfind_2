// AI-GENERATED-BEGIN: v=1; task="export subhalo energy distributions"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/phil-mansfield/chimera/hdf5"
	candidates "github.com/phil-mansfield/symfind_2/candidates/non_slop_candidates"
	"github.com/phil-mansfield/symfind_2/candidates/non_slop_candidates/symlib"
)

type method struct {
	name string
	opt  candidates.EnergyOptions
	iter bool
}

func main() {
	log.SetFlags(0)
	out := flag.String("out", "test_data/energy_distribution", "output directory")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(),
			"Usage: go run ./scripts/energy_distribution [-out DIR] BASE SUITE HOST SUBHALOS METHODS")
		fmt.Fprintln(flag.CommandLine.Output(),
			"HOST: suite index or -1; SUBHALOS: index, comma-separated list, or -1")
		fmt.Fprintln(flag.CommandLine.Output(),
			"METHODS: comma-separated tree,tree_iter,spherical,spherical_iter")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 5 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(flag.Args(), *out); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, out string) error {
	base, suite := args[0], args[1]
	if base == "~" || strings.HasPrefix(base, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		base = filepath.Join(home, strings.TrimPrefix(base[1:], "/"))
	}
	host, err := strconv.Atoi(args[2])
	if err != nil || host < -1 || host >= symlib.NSims(suite) {
		return fmt.Errorf("invalid host index %q for suite %s", args[2], suite)
	}
	methods, err := parseMethods(args[4])
	if err != nil {
		return err
	}
	hosts := []int{host}
	if host == -1 {
		hosts = make([]int, symlib.NSims(suite))
		for i := range hosts {
			hosts[i] = i
		}
	}
	hdf5.SetPanicOnError(false)
	for _, index := range hosts {
		dir := symlib.SimDir(base, suite, index)
		if err := writeHost(dir, out, suite, index, args[3], methods); err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
	}
	return nil
}

func parseMethods(arg string) ([]method, error) {
	var methods []method
	seen := map[string]bool{}
	for _, name := range strings.Split(arg, ",") {
		name = strings.TrimSpace(name)
		m := method{name: name}
		m.opt.UpdateMethod = candidates.InputOnly
		switch name {
		case "tree", "tree_iter":
			m.opt.PotentialMethod = candidates.Tree
		case "spherical", "spherical_iter":
			m.opt.PotentialMethod = candidates.Spherical
		default:
			return nil, fmt.Errorf("unknown potential method %q", name)
		}
		m.iter = strings.HasSuffix(name, "_iter")
		if !seen[name] {
			methods = append(methods, m)
			seen[name] = true
		}
	}
	return methods, nil
}

func subhaloes(arg string, n int) ([]int, error) {
	if arg == "-1" {
		out := make([]int, max(0, n-1))
		for i := range out {
			out[i] = i + 1
		}
		return out, nil
	}
	var out []int
	seen := map[int]bool{}
	for _, field := range strings.Split(arg, ",") {
		i, err := strconv.Atoi(strings.TrimSpace(field))
		if err != nil || i < 1 || i >= n {
			return nil, fmt.Errorf("subhalo index %q must be in [1,%d)", field, n)
		}
		if !seen[i] {
			out = append(out, i)
			seen[i] = true
		}
	}
	return out, nil
}

func snapshots(row []symlib.Halo, infall int) ([3]int, error) {
	final := -1
	for i := range row {
		if row[i].Ok {
			final = i
		}
	}
	if infall < 0 || infall > final {
		return [3]int{}, fmt.Errorf("infall snapshot %d incompatible with final %d", infall, final)
	}
	snaps := [3]int{infall, (infall + final) / 2, final}
	for _, snap := range snaps {
		if !row[snap].Ok {
			return snaps, fmt.Errorf("Symfind centre unavailable at snapshot %d", snap)
		}
		for d := range 3 {
			x, v := row[snap].X[d], row[snap].V[d]
			if math.IsNaN(x) || math.IsInf(x, 0) ||
				math.IsNaN(v) || math.IsInf(v, 0) {
				return snaps, fmt.Errorf("nonfinite Symfind centre at snapshot %d", snap)
			}
		}
	}
	return snaps, nil
}

func writeHost(dir, out, suite string, host int, selection string, methods []method) (err error) {
	haloes, history := symlib.ReadHaloes(dir, "Symfind-1")
	indices, err := subhaloes(selection, len(haloes))
	if err != nil {
		return err
	}
	selected := make([][3]int, len(indices))
	for i, sub := range indices {
		selected[i], err = snapshots(haloes[sub], history[sub].InfallSnap)
		if err != nil {
			return fmt.Errorf("subhalo %d: %w", sub, err)
		}
	}
	scales := symlib.ScaleFactors(dir)
	var mp, eps, h100 float64
	symlib.Param(dir, "mp", &mp)
	symlib.Param(dir, "eps", &eps)
	symlib.Param(dir, "h100", &h100)
	param := map[string]float64{"mp": mp / h100, "eps": eps / h100}
	part := symlib.NewParticles(dir)

	out = filepath.Join(out, suite)
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	path := filepath.Join(out, symlib.HaloName(dir)+".hdf5")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("output already exists: %s", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	tmp, err := os.CreateTemp(out, ".energy-*.hdf5")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Close(); err != nil {
		return err
	}
	f, err := hdf5.Open(tmp.Name(), "w+")
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}()
	for _, attr := range []struct {
		name string
		data any
	}{
		{"simulation_directory", []byte(dir)},
		{"suite", []byte(suite)},
		{"host_index", []int64{int64(host)}},
		{"mp_msun", []float64{param["mp"]}},
		{"eps_ckpc", []float64{param["eps"]}},
	} {
		if err := f.Attr("/", attr.name, attr.data); err != nil {
			return err
		}
	}
	roles := [3]string{"infall", "intermediate", "final"}
	for i, sub := range indices {
		group := fmt.Sprintf("/subhalo_%d", sub)
		if err := f.Group(group); err != nil {
			return err
		}
		for j, snap := range selected[i] {
			log.Printf("%s subhalo=%d %s snapshot=%d", dir, sub, roles[j], snap)
			param["a"] = scales[snap]
			row := part.Read(snap, sub, "all")[sub]
			err := writeSnapshot(f, group+"/"+roles[j], snap, param,
				row, haloes[sub][snap], methods)
			if err != nil {
				return fmt.Errorf("subhalo %d snapshot %d: %w", sub, snap, err)
			}
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	// Publish only complete files. Link refuses to overwrite existing output.
	if err := os.Link(tmp.Name(), path); err != nil {
		return err
	}
	log.Printf("Wrote %s", path)
	return nil
}

func writeSnapshot(f *hdf5.File, group string, snap int, param map[string]float64, row []symlib.Part, halo symlib.Halo, methods []method) error {
	if err := f.Group(group); err != nil {
		return err
	}
	for _, attr := range []struct {
		name string
		data any
	}{
		{"snapshot", []int64{int64(snap)}},
		{"scale_factor", []float64{param["a"]}},
		{"x_halo_pkpc", halo.X[:]},
		{"v_halo_kms", halo.V[:]},
	} {
		if err := f.Attr(group, attr.name, attr.data); err != nil {
			return err
		}
	}
	ids := make([]uint64, len(row))
	ok, smooth := make([]uint8, len(row)), make([]uint8, len(row))
	r, v2 := make([]float64, len(row)), make([]float64, len(row))
	var x, v [][3]float64
	var valid []int
	for i, p := range row {
		ids[i], r[i], v2[i] = p.ID(), math.NaN(), math.NaN()
		if p.Smooth() {
			smooth[i] = 1
		}
		if !p.Ok() {
			continue
		}
		ok[i] = 1
		var xx, vv [3]float64
		for d := range 3 {
			xx[d], vv[d] = float64(p.X[d]), float64(p.V[d])
			if math.IsNaN(xx[d]) || math.IsInf(xx[d], 0) ||
				math.IsNaN(vv[d]) || math.IsInf(vv[d], 0) {
				return fmt.Errorf("valid particle %d has nonfinite phase space", p.ID())
			}
		}
		x, v, valid = append(x, xx), append(v, vv), append(valid, i)
	}
	rValid := candidates.CalcR(x, halo.X)
	for j, i := range valid {
		r[i], v2[i] = rValid[j], 0
		for d := range 3 {
			dv := v[j][d] - halo.V[d]
			v2[i] += dv * dv
		}
	}
	for _, data := range []struct {
		name string
		data any
	}{
		{"id", ids}, {"ok", ok}, {"smooth", smooth},
		{"r", r}, {"v2", v2},
	} {
		if err := f.Dset(group+"/"+data.name, data.data, []int{len(row)}); err != nil {
			return err
		}
	}
	for _, m := range methods {
		// AI-GENERATED-BEGIN: v=1; task="export iterative bound fractions"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		var stats candidates.IterativeStats
		if m.iter {
			m.opt.ComputeIterativeStats = true
			m.opt.IterativeStats = &stats
		}
		// AI-GENERATED-END
		phi, bound := evaluate(param, x, v, halo, m)
		// AI-GENERATED-BEGIN: v=1; task="export iterative bound fractions"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
		if m.iter {
			if err := f.Dset(group+"/fraction_"+m.name, stats.Fraction,
				[]int{len(stats.Fraction)}); err != nil {
				return err
			}
		}
		// AI-GENERATED-END
		allPhi := make([]float64, len(row))
		allBound := make([]uint8, len(row))
		for i := range allPhi {
			allPhi[i] = math.NaN()
		}
		for j, i := range valid {
			allPhi[i] = phi[j]
			if bound[j] {
				allBound[i] = 1
			}
		}
		if err := f.Dset(group+"/phi_"+m.name, allPhi, []int{len(row)}); err != nil {
			return err
		}
		if err := f.Dset(group+"/bound_"+m.name, allBound, []int{len(row)}); err != nil {
			return err
		}
	}
	return nil
}

func evaluate(param map[string]float64, x, v [][3]float64, halo symlib.Halo, m method) ([]float64, []bool) {
	if m.iter {
		energy, _, _ := candidates.IterativeUnbinding(param, x, v,
			halo.X, halo.V, m.opt)
		bound := make([]bool, len(energy))
		for i := range energy {
			bound[i] = energy[i] < 0
			for d := range 3 {
				dv := v[i][d] - halo.V[d]
				energy[i] -= dv * dv / 2
			}
		}
		return energy, bound
	}
	bound := make([]bool, len(x))
	for i := range bound {
		bound[i] = true
	}
	phi := candidates.EnergyPotential(param, x, halo.X, bound, m.opt)
	energy := append([]float64(nil), phi...)
	candidates.UToE(energy, v, halo.V)
	for i := range bound {
		bound[i] = energy[i] < 0
	}
	return phi, bound
}

// AI-GENERATED-END
