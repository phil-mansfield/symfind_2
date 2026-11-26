// AI-GENERATED-BEGIN: v=1; task="test symlib utility interface"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
package main

import (
	"fmt"
	"os"

	"github.com/phil-mansfield/symfind_2/candidates/non_slop_candidates/symlib"
)

func main() {
	base := "/Users/phil/data/ZoomIns"
	dir := os.Getenv("SYMLIB_DATA_DIR")
	if dir == "" {
		dir = base + "/MWest/Halo004"
	}

	fmt.Printf("NSims(MWest): %d\n", symlib.NSims("MWest"))
	fmt.Printf("SimDir by index: %s\n", symlib.SimDir(base, "MWest", 0))
	fmt.Printf("SimDir by name: %s\n", symlib.SimDir(base, "MWest", "Halo004"))
	fmt.Printf("Data directory: %s\n", dir)
	fmt.Printf("SuiteName: %s\n", symlib.SuiteName(dir))
	fmt.Printf("HaloName: %s\n", symlib.HaloName(dir))

	a := symlib.ScaleFactors(dir)
	fmt.Printf("ScaleFactors: n=%d first=%.12g middle=%.12g last=%.12g\n",
		len(a), a[0], a[len(a)/2], a[len(a)-1])

	for _, name := range []string{
		"H0", "Om0", "Ob0", "sigma8", "ns", "mp", "eps", "h100",
	} {
		var value float64
		symlib.Param(dir, name, &value)
		fmt.Printf("Param(%s): %.12g\n", name, value)
	}
	var nSnap int
	symlib.Param(dir, "n_snap", &nSnap)
	fmt.Printf("Param(n_snap): %d\n", nSnap)
	var flat bool
	symlib.Param(dir, "flat", &flat)
	fmt.Printf("Param(flat): %t\n", flat)
}

// AI-GENERATED-END
