package layout

// This is almost the same as the old bounds.go I wrote for guppy

import (
	"math"
)

const (
	BoundsBins = 128
)

type VecElem interface {
	float32 | float64
}


// periodicRangeContains returns true if x is within [start, end] and false
// otherwise.
func periodicRangeContains[V VecElem](start, end, x, L V)  bool {
	if end < L {
		return start <= x && end >= x
	} else {
		return end - L >= x || start <= x
	}
}

// periodiRangeOverlap returns true if two periodic ranges [start1, end1]
// and [start2, end2] overlap and false otherwise.
func periodicRangeOverlap[V VecElem](start1, end1, start2, end2, L V) bool {
	return periodicRangeContains(start1, end1, start2, L) ||
		periodicRangeContains(start2, end2, start1, L) 
		
}

// PeriodicOverlap returns true if two 3D periodic bounding boxes
// overlap and false otherwise. The bounds are formatted as [start_x, start_y,
// start_z, end_x, end_y, end_z]. start_i must be in [0, L] and end_i must be in
// the range [start_i, start_i + L]. 
func PeriodicOverlap[V VecElem](b1, b2 []V, L V) bool {
	overlap := true
	for dim := 0; dim < 3; dim++ {
		overlap = overlap && periodicRangeOverlap(b1[dim], b1[dim+3],
			b2[dim], b2[dim+3], L)
	}
	return overlap
}

// binRanges computes the maximum and minimum value in each bin and assigns
// those values to maxes and mins, respectively. If there are no particles
// in a bin, mins is set to -1 and maxes is set to L.
func binRanges[V VecElem](x [][3]V, L V, dim int, mins, maxes []V) {
	// Sentinel values indicating that there are no particles in these bins.
	for i := range mins {
		mins[i] = -1
		maxes[i] = -1
	}
	
	bins := len(mins)
	dx := L / V(bins)
	
	for i := range x {
		xi := x[i][dim];

		var binIdx int
		if xi < 0 {
			binIdx = int(math.Floor(float64(xi / dx)))
		} else {
			binIdx = int(xi / dx)
		}
		
		if binIdx < 0 { binIdx += bins }
		if binIdx >= bins { binIdx -= bins }
		
		if mins[binIdx] == -1 || xi < mins[binIdx] { mins[binIdx] = xi }
		if mins[binIdx] == -1 || xi > maxes[binIdx] { maxes[binIdx] = xi }
	}
}

// startingBin returns the index of the first bin with particles in it.
func startingBin[V VecElem](mins []V) int {
	for i := range mins {
		if mins[i] >= 0 { return i }
	}
	return -1
}

// endingBin returns the index of the last bin with particles in it.
func endingBin[V VecElem](mins []V) int {
	for i := len(mins) - 1; i >= 0; i-- {
		if (mins[i] >= 0) { return i }
	}
	return -1
}

// nextUsedBin returns the next bin after i which has particles in it.
func nextUsedBin[V VecElem](mins []V, i int) int {
	for j := i + 1; j < len(mins); j++ {
		if mins[j] >= 0 { return j }
	}
	return -1
}

// periodicRange is a helper-function for PeriodicBounds, which computes
// the 1D bounding range for x along the given dimension, dim. Otherwise, it
// acts identically.
func periodicRange[V VecElem](x [][3]V, L V, dim int, bounds []V) {
	mins, maxes := make([]V, BoundsBins), make([]V, BoundsBins)
  
	binRanges(x, L, dim, mins, maxes)
	start := startingBin(mins)
	end := endingBin(mins)

	if start == -1 {
		return
	}
	
	maxGapWidth := L + mins[start] - maxes[end]
	// AI-GENERATED-BEGIN: v=1; task="preserve-periodic-endpoints"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	lower, upper := mins[start], maxes[end]
	// AI-GENERATED-END

	// i points to the start of each gap
	for i := start; i < end; {
		// j points to the end of each gap
		j := nextUsedBin(mins, i)
		if j == -1 { break }
		
		if mins[j] - maxes[i] > maxGapWidth {
			// AI-GENERATED-BEGIN: v=1; task="preserve-periodic-endpoints"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
			lower, upper = mins[j], maxes[i]
			// AI-GENERATED-END
			maxGapWidth = mins[j] - maxes[i]
		}
		
		i = j
	}
	
	// AI-GENERATED-BEGIN: v=1; task="preserve-periodic-endpoints"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"
	bounds[dim] = lower
	if upper < lower {
		wrapped := upper + L
		// Ensure that unwrapping cannot move the endpoint inside the box.
		if wrapped-L < upper {
			switch any(upper).(type) {
			case float32:
				wrapped = V(math.Nextafter32(float32(wrapped),
					float32(math.Inf(1))))
			case float64:
				wrapped = V(math.Nextafter(float64(wrapped), math.Inf(1)))
			}
		}
		upper = wrapped
	}
	bounds[dim+3] = upper
	// AI-GENERATED-END
}

// PeriodicBounds returns the smallest bounding box that encloses all the
// points in x within a periodic box with dimensions [0, L)^3. The bounding box
// is output as a length-6 array, The first three indexes given the "lower"
// corner of the box, which will always be in [0, L)^3, and the upper three 
// give the "upper" corner, which may contain values greater than L if the 
// particle distribution spans the boundary of the box.
//
// If x is empty, the returned bounds array is all zeros.
func PeriodicBounds[V VecElem](x [][3]V, L V) []V {
	bounds := make([]V, 6)
	for dim := 0; dim < 3; dim++ {
		periodicRange(x, L, dim, bounds)
	}

	return bounds
}
