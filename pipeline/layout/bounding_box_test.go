package layout

import "testing"

// AI-GENERATED-BEGIN: v=1; task="test-periodic-endpoints"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
func TestPeriodicEndpoints(t *testing.T) {
	t.Run("float32", periodicEndpoints[float32])
	t.Run("float64", periodicEndpoints[float64])
}

func periodicEndpoints[V VecElem](t *testing.T) {
	t.Helper()
	cases := []struct {
		name  string
		in    []V
		lower V
	}{
		{name: "ordinary", in: []V{.1, .2}, lower: .1},
		{name: "wrapped .2", in: []V{.2, .9}, lower: .9},
		{name: "wrapped .3", in: []V{.3, .9}, lower: .9},
		{name: "singleton", in: []V{.2}, lower: .2},
		{name: "origin", in: []V{0}, lower: 0},
	}
	for _, test := range cases {
		x := make([][3]V, len(test.in))
		for i, value := range test.in {
			x[i] = [3]V{value, value, value}
		}
		got := PeriodicBounds(x, V(1))
		for dim := 0; dim < 3; dim++ {
			if got[dim] != test.lower {
				// The lower endpoint must retain the original coordinate.
				t.Errorf("%s: dimension %d lower: got %v, want %v",
					test.name, dim, got[dim], test.lower)
			}
			for _, value := range test.in {
				if !periodicRangeContains(got[dim], got[dim+3], value, V(1)) {
					// Every original point must remain inside the bounds.
					t.Errorf("%s: dimension %d bounds [%v, %v] exclude %v",
						test.name, dim, got[dim], got[dim+3], value)
				}
			}
		}
	}
}

// AI-GENERATED-END
