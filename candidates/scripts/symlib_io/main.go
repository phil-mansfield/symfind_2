// AI-GENERATED-BEGIN: v=1; task="demonstrate symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
package main

import (
	"fmt"
	"os"

	"github.com/phil-mansfield/symfind_2/candidates/non_slop_candidates/symlib"
)

func main() {
	dir := os.Getenv("SYMLIB_DATA_DIR")
	if dir == "" {
		dir = "/Users/phil/data/ZoomIns/MWest/Halo004"
	}
	snap, halo, mode := 180, 12, "smooth"
	fmt.Printf("Data directory: %s\n", dir)
	fmt.Printf("Selection: snap=%d halo=%d mode=%s\n", snap, halo, mode)

	for _, finder := range []string{"RCT", "Symfind-1"} {
		haloes, history := symlib.ReadHaloes(dir, finder)
		fmt.Printf("ReadHaloes(%s): haloes=%d snapshots=%d\n",
			finder, len(haloes), len(haloes[0]))
		h := haloes[halo][snap]
		fmt.Printf("  Ok: %t\n", h.Ok)
		if h.Ok {
			fmt.Printf("  X: %.6g\n", h.X)
			fmt.Printf("  V: %.6g\n", h.V)
			fmt.Printf("  M: %.6g\n", h.M)
			fmt.Printf("  R50: %.6g\n", h.R50)
		}
		fmt.Printf("  History: MpeakPre=%.6g InfallSnap=%d\n",
			history[halo].MpeakPre, history[halo].InfallSnap)
	}

	part := symlib.NewParticles(dir)
	fmt.Println("NewParticles: ready")
	counts := part.Count(snap, halo, mode)
	fmt.Printf("Count: %d\n", counts[halo])
	rows := part.Read(snap, halo, mode)
	row := rows[halo]
	fmt.Printf("Read: %d particles; first %d follow\n", len(row), min(3, len(row)))
	for i, p := range row[:min(3, len(row))] {
		fmt.Printf("  [%d] ID=%d Ok=%t Smooth=%t\n", i, p.ID(), p.Ok(), p.Smooth())
		fmt.Printf("    X: %.6g\n", p.X)
		fmt.Printf("    V: %.6g\n", p.V)
		fmt.Printf("    E: %.6g\n", p.E)
	}
	cores := part.CoreIndices(snap, halo, mode)[halo]
	fmt.Printf("CoreIndices: n=%d first=%v\n", len(cores), cores[:min(8, len(cores))])
	for _, field := range []string{"x", "v"} {
		accuracy := part.Accuracy(snap, halo, field)
		fmt.Printf("Accuracy(%s): %.6g\n", field, accuracy[halo])
	}

	// Mutate a local copy to demonstrate setters without changing the read.
	if len(row) > 0 {
		p := row[0]
		p.SetID(p.ID() + 1)
		p.SetOk(!p.Ok())
		p.SetSmooth(!p.Smooth())
		fmt.Printf("Setters on copy: ID=%d Ok=%t Smooth=%t\n",
			p.ID(), p.Ok(), p.Smooth())
	}
}

// AI-GENERATED-END
