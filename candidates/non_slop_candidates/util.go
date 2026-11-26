package candidates

import "slices"

// This contains some simple functions that will be used across candidates

// V32ToV64
func V32ToV64(v32 [][3]float32, v64Buf ...[][3]float64) [][3]float64 {
	v64 := GetBuffer(v64Buf, len(v32))
	for i := range v64 {
		for dim := range v64[i] {
			v64[i][dim] = float64(v32[i][dim])
		}
	}

	return v64
}

// GetBuffer is a utility for making the func X(a []int, buf ...[]int) buffer
// convention more ergonomic. If not buffer is provided, it allocates one. If
// a buffer is provided, it resizes it with slice.Grow and list-slicing and
// returns it without modifying the contents.
func GetBuffer[X any](x [][]X, n int) []X {
	if len(x) == 0 {
		return make([]X, n)
	} else {
		return slices.Grow(x[0], n)[:n]
	}
}
