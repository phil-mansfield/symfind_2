package symlib

// AI-GENERATED-BEGIN: v=1; task="implement symlib utilities"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// AI-GENERATED-END

// NSims is the euqivalent of Python's n_hosts and returns the number of
// simulations in a suite.
func NSims(suite string) int {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib utilities"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return len(suiteHalos(suite))
	// AI-GENERATED-END
}

// SimDir is the equivalent of Python symlib's get_host_directory. It returns
// the name of the direcotry containing simulation data. base is the base
// directory, suite is the simulation suite, and halo is either a string giving
// the halo name or the index of the halo, an int in [0, NSims).
func SimDir(base, suite string, halo any) string {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib utilities"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	var name string
	switch halo := halo.(type) {
	case string:
		name = halo
	case int:
		names := suiteHalos(suite)
		if halo < 0 || halo >= len(names) {
			panic(fmt.Sprintf("halo index %d outside suite %s", halo, suite))
		}
		name = names[halo]
	default:
		panic(fmt.Sprintf("halo must be string or int, got %T", halo))
	}
	return filepath.Join(base, strings.TrimSuffix(suite, "LR"), name)
	// AI-GENERATED-END
}

// SuiteName returns the name of the suite corresponding to the given
// simulation directory. It does not preserve aliases like "SymphonyMilkyWayLR"
// and instead returns the underlying suite name.
func SuiteName(simDir string) string {
	// (this is just the second-to-last element of the path after it has been
	// cleaned of /'s)
	// AI-GENERATED-BEGIN: v=1; task="implement symlib utilities"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return filepath.Base(filepath.Dir(filepath.Clean(simDir)))
	// AI-GENERATED-END
}

// HaloName returns the name of the halo
func HaloName(simDir string) string {
	// (this is just the last element of the path after it has been
	// cleaned of /'s)
	// AI-GENERATED-BEGIN: v=1; task="implement symlib utilities"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	return filepath.Base(filepath.Clean(simDir))
	// AI-GENERATED-END
}

// ScaleFactors returns the scale factors of each snapshot in a given
// simulation.
//
// The behaviour of this function is complicated to specify and should be
// treated as a pure port of the Python scale_factors functions.
func ScaleFactors(simDir string) []float64 {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib utilities"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	suite := SuiteName(simDir)
	if !strings.ContainsAny(simDir, `/\`) {
		suite = simDir
	}
	var start float64
	var n int
	switch suite {
	case "SymphonyLMC", "SymphonyGroup", "SymphonyMilkyWayDisk",
		"SymphonyMilkyWayDiskDMO", "EDEN_MilkyWay_8K", "EDEN_MilkyWay_16K",
		"SymphonyMilkyWay_ns=1", "SymphonyMilkyWay", "MWest",
		"SymphonyMilkyWayLR", "SymphonyMilkyWayHR":
		start, n = 0.05, 236
	case "SymphonyLCluster", "SymphonyCluster", "SymphonyClusterCorrupted":
		start, n = 0.075, 200
	case "SymphonyMilkyWayHighCadence":
		start, n = 0.01, 4098
	case "HighCadence":
		start, n = 0.05, 1000
	default:
		panic("unknown scale-factor suite: " + suite)
	}

	path := filepath.Join(simDir, "halos", "snap_scale.dat")
	if _, err := os.Stat(path); err == nil {
		r := openDisk(path)
		defer r.close()
		return readValues[float64](r, readLong(r))
	} else if !os.IsNotExist(err) {
		panic(err)
	}
	a := make([]float64, n)
	lo := math.Log10(start)
	for i := range a {
		a[i] = math.Pow(10, lo+float64(i)*(-lo)/float64(n-1))
	}
	return a
	// AI-GENERATED-END
}

// Param is an alternate interface to Python's simulation_parameters, writing
// the value of a named parameter to out. It supports the following parameters
// with the same meanings as in the Python implementaiton. Type mismatches lead
// to a panic.
//
// float64: H0, Om0, Ob0, sigma8, ns, mp, eps, h100
//
// int: n_snap
//
// bool: flat
func Param[T any](simDir, paramName string, out *T) {
	// AI-GENERATED-BEGIN: v=1; task="implement symlib utilities"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if out == nil {
		panic("nil parameter destination")
	}
	if paramName == "n_snap" {
		dst, ok := any(out).(*int)
		if !ok {
			panic("n_snap requires *int")
		}
		*dst = len(ScaleFactors(simDir))
		return
	}
	suite := simDir
	if strings.ContainsAny(simDir, `/\`) {
		suite = SuiteName(simDir)
	}
	values, flat := suiteParameters(suite)
	if paramName == "flat" {
		dst, ok := any(out).(*bool)
		if !ok {
			panic("flat requires *bool")
		}
		*dst = flat
		return
	}
	value, ok := values[paramName]
	if !ok {
		panic(fmt.Sprintf("unknown parameter %q in suite %s", paramName, suite))
	}
	dst, ok := any(out).(*float64)
	if !ok {
		panic(paramName + " requires *float64")
	}
	*dst = value
	// AI-GENERATED-END
}
