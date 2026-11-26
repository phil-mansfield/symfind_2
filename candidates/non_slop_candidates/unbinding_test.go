package candidates

// AI-GENERATED-BEGIN: v=1; task="test unbinding energies and statistics"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"math"
	"slices"
	"testing"
)

func TestUnbinding(t *testing.T) {
	t.Run("float32", func(t *testing.T) { testUnbinding[float32](t) })
	t.Run("float64", func(t *testing.T) { testUnbinding[float64](t) })
}

func testUnbinding[F Float](t *testing.T) {
	// Coincident spherical shells each contribute -1; kinetic energies
	// are 0, 2, and 50. Losing the fastest particle then unbinds the second.
	param := map[string]float64{"mp": 1 / GCosmo, "eps": 1, "a": 1}
	inf := math.Inf(1)
	for _, tc := range []struct {
		name  string
		v     [][3]F
		opt   EnergyOptions
		want  []float64
		frac  []float64
		wantV [3]F
	}{
		{name: "cascade", v: [][3]F{{}, {2}, {10}}, want: []float64{-1, inf, inf}, frac: []float64{2.0 / 3, 1.0 / 3, 1.0 / 3}},
		{name: "one loop", v: [][3]F{{}, {2}, {10}}, opt: EnergyOptions{Loops: 1}, want: []float64{-3, -1, inf}, frac: []float64{2.0 / 3}},
		{name: "two loops", v: [][3]F{{}, {2}, {10}}, opt: EnergyOptions{Loops: 2}, want: []float64{-2, inf, inf}, frac: []float64{2.0 / 3, 1.0 / 3}},
		{name: "all bound", v: [][3]F{{}, {}}, want: []float64{-2, -2}, frac: []float64{1}},
		{name: "mean update", v: [][3]F{{1}, {1}}, opt: EnergyOptions{UpdateMethod: UpdateByMean}, want: []float64{-2, -2}, frac: []float64{1, 1}, wantV: [3]F{1}},
		{name: "core update", v: [][3]F{{1}, {1}}, opt: EnergyOptions{UpdateMethod: UpdateByCore, CoreCount: 1}, want: []float64{-2, -2}, frac: []float64{1, 1}, wantV: [3]F{1}},
		{name: "mask update", v: [][3]F{{1}, {1}}, opt: EnergyOptions{UpdateMethod: UpdateByMask, CenterMask: []bool{true, false}}, want: []float64{-2, -2}, frac: []float64{1, 1}, wantV: [3]F{1}},
		{name: "mean loop limit", v: [][3]F{{1}, {1}}, opt: EnergyOptions{UpdateMethod: UpdateByMean, Loops: 1}, want: []float64{-1.5, -1.5}, frac: []float64{1}, wantV: [3]F{1}},
		{name: "all removed", v: [][3]F{{10}}, want: []float64{inf}, frac: []float64{0}},
		{name: "tree dissolves", v: [][3]F{{}, {2}, {10}}, opt: EnergyOptions{PotentialMethod: Tree}, want: []float64{inf, inf, inf}, frac: []float64{1.0 / 3, 0}},
		{name: "lost tracers", v: [][3]F{{}, {2}, {10}}, opt: EnergyOptions{UpdateMethod: UpdateByMask, CenterMask: []bool{false, false, true}}, want: []float64{-3, -1, inf}, frac: []float64{2.0 / 3}},
		{name: "empty", want: []float64{}, frac: []float64{0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := make([][3]F, len(tc.v))
			stats := &IterativeStats{Fraction: []float64{99}}
			opt := tc.opt
			opt.ComputeIterativeStats, opt.IterativeStats = true, stats
			// Reusing caller-owned statistics must replace the previous call.
			for range 2 {
				got, x0, v0 := IterativeUnbinding(param, x, tc.v,
					[3]F{}, [3]F{}, opt)
				// Every input retains one energy at its original index.
				if len(got) != len(tc.want) {
					t.Fatalf("IterativeUnbinding(%v, %+v): got %v, want %v",
						tc.v, opt, got, tc.want)
				}
				for i := range got {
					// Removed particles require positive infinity, never NaN.
					if float64(got[i]) != tc.want[i] {
						t.Errorf("IterativeUnbinding(%v, %+v) particle %d: got %g, want %g",
							tc.v, opt, i, got[i], tc.want[i])
					}
				}
				// Each evaluation, including early returns, contributes a fraction.
				if !slices.Equal(stats.Fraction, tc.frac) {
					t.Errorf("IterativeUnbinding(%v, %+v) fractions: got %v, want %v",
						tc.v, opt, stats.Fraction, tc.frac)
				}
				// Centre updates retain their behavior, including loop-limit exits.
				if x0 != [3]F{} || v0 != tc.wantV {
					t.Errorf("IterativeUnbinding(%v, %+v) centres: got %v, %v, want [0 0 0], %v",
						tc.v, opt, x0, v0, tc.wantV)
				}
			}
		})
	}
}

func TestUnbindingStats(t *testing.T) {
	param := map[string]float64{"mp": 1 / GCosmo, "eps": 1, "a": 1}
	x := [][3]float64{{}}
	for _, tc := range []struct {
		name string
		opt  EnergyOptions
	}{
		{name: "default"},
		{name: "disabled nil", opt: EnergyOptions{}},
		{name: "disabled output", opt: EnergyOptions{IterativeStats: &IterativeStats{Fraction: []float64{99}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []float64
			if tc.name == "default" {
				got, _, _ = IterativeUnbinding(param, x, x,
					[3]float64{}, [3]float64{})
			} else {
				got, _, _ = IterativeUnbinding(param, x, x,
					[3]float64{}, [3]float64{}, tc.opt)
			}
			// Statistics are optional and must not change energy results.
			if want := []float64{-1}; !slices.Equal(got, want) {
				t.Errorf("IterativeUnbinding(%+v): got %v, want %v",
					tc.opt, got, want)
			}
			// Disabled statistics must leave supplied output untouched.
			if tc.opt.IterativeStats != nil &&
				!slices.Equal(tc.opt.IterativeStats.Fraction, []float64{99}) {
				t.Errorf("disabled statistics: got %v, want [99]",
					tc.opt.IterativeStats.Fraction)
			}
		})
	}
	t.Run("enabled nil", func(t *testing.T) {
		defer func() {
			// Enabled statistics require caller-owned output storage.
			if got := recover(); got == nil {
				t.Error("IterativeUnbinding with enabled nil statistics: got no panic, want panic")
			}
		}()
		IterativeUnbinding(param, x, x, [3]float64{}, [3]float64{},
			EnergyOptions{ComputeIterativeStats: true})
	})
}

// AI-GENERATED-END
