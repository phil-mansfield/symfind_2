package candidates

// AI-GENERATED-BEGIN: v=1; task="test radial profile contracts"; reviewer="Phil Mansfield"; tool="Codex"; review="approved"

// Human note: I read a lot of this, but I wasn't able to verify all of it due
// to time constraints. I've approved of the high level test descriptions,
// though.

import (
	"fmt"
	"math"
	"math/big"
	"reflect"
	"slices"
	"testing"
)

// Resize.1: Allocate zeroed buffers through a nil receiver.
// Resize.2: Resize an existing receiver and zero all active elements.
// Resize.3: Reuse backing arrays when capacity suffices.
// Resize.4: Accept empty size lists and zero-length buffers.
// Resize.5: Reject negative sizes before mutation.
func TestProfileResize(t *testing.T) {
	cases := []struct {
		name         string
		nilBuffer    bool
		ints, floats []int
	}{
		{name: "Resize.1/nil", nilBuffer: true, ints: []int{2, 3}, floats: []int{4}},
		{name: "Resize.2/grow", ints: []int{8, 5, 2}, floats: []int{7, 6, 1}},
		{name: "Resize.2/shrink", ints: []int{1}, floats: []int{2}},
		{name: "Resize.2/repeat", ints: []int{4, 4}, floats: []int{4, 4}},
		{name: "Resize.4/empty"},
		{name: "Resize.4/zero", ints: []int{0, 2}, floats: []int{1, 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pbuf := dirtyProfileBuffer()
			if tc.nilBuffer {
				pbuf = nil
			}
			got := pbuf.Resize(tc.ints, tc.floats)
			// A nil result cannot expose the requested buffers.
			if got == nil {
				t.Fatal("Resize returned nil, want a buffer")
			}
			// Existing receivers must retain their identity.
			if pbuf != nil && got != pbuf {
				t.Fatal("Resize replaced a non-nil receiver")
			}
			checkProfileScratch(t, got, tc.ints, tc.floats)
		})
	}
	t.Run("Resize.3/capacity", func(t *testing.T) {
		pbuf := dirtyProfileBuffer()
		ints := []*int64{&pbuf.Ints[0][0], &pbuf.Ints[1][0]}
		floats := []*float64{&pbuf.Floats[0][0], &pbuf.Floats[1][0]}
		outerInts, outerFloats := &pbuf.Ints[0], &pbuf.Floats[0]
		pbuf.Resize([]int{2, 3}, []int{3, 2})
		// Resizing within capacity must preserve outer slice storage.
		if &pbuf.Ints[0] != outerInts || &pbuf.Floats[0] != outerFloats {
			t.Fatal("Resize within capacity replaced outer backing storage")
		}
		for i := range ints {
			// Every retained inner buffer must also reuse sufficient capacity.
			if &pbuf.Ints[i][0] != ints[i] || &pbuf.Floats[i][0] != floats[i] {
				t.Errorf("Resize within capacity replaced inner buffer %d", i)
			}
		}
		pbuf.Ints[0][0], pbuf.Floats[0][0] = 9, 9
		pbuf.Resize([]int{4, 4}, []int{4, 4})
		checkProfileScratch(t, pbuf, []int{4, 4}, []int{4, 4})
	})
	for _, tc := range []struct {
		name         string
		ints, floats []int
	}{
		{name: "negative integer", ints: []int{1, -1}, floats: []int{2}},
		{name: "negative float", ints: []int{1}, floats: []int{2, -1}},
	} {
		t.Run("Resize.5/"+tc.name, func(t *testing.T) {
			pbuf := dirtyProfileBuffer()
			want := dirtyProfileBuffer()
			profilePanic(t, func() { pbuf.Resize(tc.ints, tc.floats) })
			// Validation must precede clearing or resizing any buffer.
			if !reflect.DeepEqual(pbuf, want) {
				t.Fatalf("Resize(%v, %v) changed buffers before panic", tc.ints, tc.floats)
			}
		})
	}
}

// NewRadialProfile.1: Initialize centers, bounds, counts, and NaN moments.
// NewRadialProfile.2: Reject invalid bounds and bin counts.
func TestNewProfile(t *testing.T) {
	for _, tc := range []struct {
		name   string
		lo, hi float64
		n      int
	}{
		{name: "one bin", lo: 1, hi: 10, n: 1},
		{name: "several bins", lo: 0.01, hi: 100, n: 8},
	} {
		t.Run("NewRadialProfile.1/"+tc.name, func(t *testing.T) {
			x0, v0 := [3]float64{1, 2, 3}, [3]float64{-4, 5, 6}
			got := NewRadialProfile(x0, v0, tc.lo, tc.hi, tc.n)
			want := emptyTestProfile(tc.lo, tc.hi, tc.n)
			want.X0, want.V0 = x0, v0
			checkProfile(t, got, want)
		})
	}
	for _, tc := range invalidProfileBounds() {
		t.Run("NewRadialProfile.2/"+tc.name, func(t *testing.T) {
			profilePanic(t, func() {
				NewRadialProfile([3]float64{}, [3]float64{}, tc.lo, tc.hi, tc.n)
			})
		})
	}
}

// Reset.1: Replace centers and bounds; clear counts and restore NaNs.
// Reset.2: Grow and shrink, reusing sufficient capacity.
// Reset.3: Reject invalid arguments before mutation.
func TestProfileReset(t *testing.T) {
	for _, tc := range []struct {
		name  string
		n     int
		start int
		reuse bool
	}{
		{name: "Reset.1/replace", n: 4, reuse: true},
		{name: "Reset.2/shrink", n: 2, reuse: true},
		{name: "Reset.2/grow", n: 9},
		{name: "Reset.2/grow within capacity", n: 4, start: 2, reuse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := populatedTestProfile()
			if tc.start != 0 {
				got.N = got.N[:tc.start]
				got.V2Mean = got.V2Mean[:tc.start]
				got.V2Var = got.V2Var[:tc.start]
			}
			n, mean, variance := &got.N[0], &got.V2Mean[0], &got.V2Var[0]
			x0, v0 := [3]float64{8, 9, 10}, [3]float64{-1, 2, -3}
			got.Reset(x0, v0, 0.1, 100, tc.n)
			want := emptyTestProfile(0.1, 100, tc.n)
			want.X0, want.V0 = x0, v0
			checkProfile(t, got, want)
			// Reset must reuse all three arrays when capacity suffices.
			if tc.reuse && (&got.N[0] != n || &got.V2Mean[0] != mean ||
				&got.V2Var[0] != variance) {
				t.Fatalf("Reset to %d bins replaced sufficient storage", tc.n)
			}
		})
	}
	for _, tc := range invalidProfileBounds() {
		t.Run("Reset.3/"+tc.name, func(t *testing.T) {
			got := populatedTestProfile()
			want := cloneTestProfile(got)
			profilePanic(t, func() {
				got.Reset([3]float64{9}, [3]float64{8}, tc.lo, tc.hi, tc.n)
			})
			checkProfile(t, got, want)
		})
	}
}

// Insert.1: Classify exact edges, neighboring radii, inner and outer points.
// Insert.2: Subtract nonzero centers using float64 arithmetic.
// Insert.3: Compare counts and moments with direct two-pass statistics.
// Insert.4: Compare a single insertion with multiple batches.
// Insert.5: Accept nil, fresh, and dirty reused workspace.
// Insert.6: Leave the profile unchanged for empty input.
// Insert.7: Reject unequal lengths and overflow before committing changes.
func TestProfileInsert(t *testing.T) {
	for _, tc := range []struct {
		name   string
		r      float32
		inner  uint32
		counts []uint32
	}{
		{name: "origin", r: 0, inner: 1, counts: []uint32{0, 0}},
		{name: "below minimum", r: 0.5, inner: 1, counts: []uint32{0, 0}},
		{name: "minimum", r: 1, inner: 1, counts: []uint32{0, 0}},
		{name: "above minimum", r: math.Nextafter32(1, 2), counts: []uint32{1, 0}},
		{name: "below middle", r: math.Nextafter32(10, 0), counts: []uint32{1, 0}},
		{name: "middle", r: 10, counts: []uint32{1, 0}},
		{name: "above middle", r: math.Nextafter32(10, 20), counts: []uint32{0, 1}},
		{name: "maximum", r: 100, counts: []uint32{0, 1}},
		{name: "above maximum", r: math.Nextafter32(100, 200), counts: []uint32{0, 0}},
	} {
		t.Run("Insert.1/"+tc.name, func(t *testing.T) {
			got := emptyTestProfile(1, 100, 2)
			got.Insert([][3]float32{{tc.r, 0, 0}}, [][3]float32{{2, 0, 0}}, nil)
			want := emptyTestProfile(1, 100, 2)
			want.N, want.NInner = tc.counts, tc.inner
			for i, n := range want.N {
				if n != 0 {
					want.V2Mean[i] = 4
				}
			}
			checkProfile(t, got, want)
		})
	}
	for _, tc := range []struct {
		name   string
		x0, v0 [3]float64
		x, v   [][3]float32
	}{
		{name: "Insert.2/translated", x0: [3]float64{10, -2, 1}, v0: [3]float64{2, 3, -1}, x: [][3]float32{{13, 2, 1}, {10, -2, 21}}, v: [][3]float32{{3, 5, 1}, {2, 3, 2}}},
		{name: "Insert.2/conversion before subtraction", x0: [3]float64{16777217}, v0: [3]float64{16777217}, x: [][3]float32{{16777220, 0, 0}}, v: [][3]float32{{16777220, 0, 0}}},
		{name: "Insert.3/two pass", x: [][3]float32{{2, 0, 0}, {3, 0, 0}, {4, 0, 0}, {20, 0, 0}}, v: [][3]float32{{1, 2, 0}, {2, 3, 0}, {4, 1, 0}, {0, 3, 0}}},
		{name: "Insert.3/constant speed", x: [][3]float32{{2, 0, 0}, {3, 0, 0}}, v: [][3]float32{{1, 2, 0}, {-1, -2, 0}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := emptyTestProfile(1, 1000, 3)
			got.X0, got.V0 = tc.x0, tc.v0
			want := directTestProfile(got, tc.x, tc.v)
			got.Insert(tc.x, tc.v, nil)
			checkProfile(t, got, want)
		})
	}
	x, v := profileParticles()
	for _, tc := range []struct {
		name      string
		batch     int
		workspace func() *RadialProfileBuffer
	}{
		{name: "Insert.4/single", batch: len(x)},
		{name: "Insert.4/pairs", batch: 2},
		{name: "Insert.4/singletons", batch: 1},
		{name: "Insert.5/nil", batch: 2},
		{name: "Insert.5/fresh", batch: 2, workspace: func() *RadialProfileBuffer { return &RadialProfileBuffer{} }},
		{name: "Insert.5/dirty", batch: 2, workspace: dirtyProfileBuffer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := emptyTestProfile(1, 10000, 4)
			want := directTestProfile(got, x, v)
			var pbuf *RadialProfileBuffer
			if tc.workspace != nil {
				pbuf = tc.workspace()
			}
			for start := 0; start < len(x); start += tc.batch {
				end := min(start+tc.batch, len(x))
				got.Insert(x[start:end], v[start:end], pbuf)
			}
			checkProfile(t, got, want)
		})
	}
	t.Run("Insert.6/empty", func(t *testing.T) {
		got := populatedTestProfile()
		want := cloneTestProfile(got)
		got.Insert(nil, nil, nil)
		checkProfile(t, got, want)
	})
	for _, tc := range []struct {
		name       string
		x, v       [][3]float32
		bin, inner bool
	}{
		{name: "missing velocity", x: [][3]float32{{2, 0, 0}}},
		{name: "extra velocity", v: [][3]float32{{}}},
		{name: "bin overflow", x: [][3]float32{{2, 0, 0}}, v: [][3]float32{{}}, bin: true},
		{name: "inner overflow", x: [][3]float32{{}}, v: [][3]float32{{}}, inner: true},
	} {
		t.Run("Insert.7/"+tc.name, func(t *testing.T) {
			got := populatedTestProfile()
			if tc.bin {
				got.N[0] = math.MaxUint32
			}
			if tc.inner {
				got.NInner = math.MaxUint32
			}
			want := cloneTestProfile(got)
			profilePanic(t, func() { got.Insert(tc.x, tc.v, nil) })
			checkProfile(t, got, want)
		})
	}
}

// Merge.1: Compare merging partitions with the combined particle statistics.
// Merge.2: Handle empty and singleton bins without propagating invalid NaNs.
// Merge.3: Add inner and bin counts without changing the source profile.
// Merge.4: Reject incompatible centers, grids, and array lengths.
// Merge.5: Accept nil, fresh, and dirty reused workspace.
// Merge.6: Reject count overflow before committing changes.
func TestProfileMerge(t *testing.T) {
	x, v := profileParticles()
	for _, tc := range []struct {
		name      string
		split     int
		workspace func() *RadialProfileBuffer
	}{
		{name: "Merge.1/partition", split: 3},
		{name: "Merge.1/singleton partition", split: 1},
		{name: "Merge.5/nil", split: 2},
		{name: "Merge.5/fresh", split: 2, workspace: func() *RadialProfileBuffer { return &RadialProfileBuffer{} }},
		{name: "Merge.5/dirty", split: 2, workspace: dirtyProfileBuffer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := emptyTestProfile(1, 10000, 4)
			got := directTestProfile(base, x[:tc.split], v[:tc.split])
			source := directTestProfile(base, x[tc.split:], v[tc.split:])
			wantSource := cloneTestProfile(source)
			want := directTestProfile(base, x, v)
			var pbuf *RadialProfileBuffer
			if tc.workspace != nil {
				pbuf = tc.workspace()
			}
			got.Merge(source, pbuf)
			checkProfile(t, got, want)
			checkProfile(t, source, wantSource)
			// Reuse the same workspace for another merge with a different shape.
			other := emptyTestProfile(1, 100, 2)
			other.Merge(emptyTestProfile(1, 100, 2), pbuf)
			checkProfile(t, other, emptyTestProfile(1, 100, 2))
		})
	}
	for _, tc := range []struct {
		name        string
		left, right []float64
	}{
		{name: "empty empty"},
		{name: "empty singleton", right: []float64{3}},
		{name: "singleton empty", left: []float64{3}},
		{name: "empty multiple", right: []float64{1, 3, 7}},
		{name: "multiple empty", left: []float64{1, 3, 7}},
		{name: "singleton singleton", left: []float64{1}, right: []float64{3}},
		{name: "singleton multiple", left: []float64{1}, right: []float64{3, 7}},
		{name: "multiple singleton", left: []float64{1, 3}, right: []float64{7}},
	} {
		t.Run("Merge.2/"+tc.name, func(t *testing.T) {
			got, source := speedTestProfile(tc.left), speedTestProfile(tc.right)
			wantSource := cloneTestProfile(source)
			values := append(slices.Clone(tc.left), tc.right...)
			want := speedTestProfile(values)
			got.Merge(source, nil)
			checkProfile(t, got, want)
			checkProfile(t, source, wantSource)
		})
	}
	t.Run("Merge.3/counts and source", func(t *testing.T) {
		got, source := populatedTestProfile(), populatedTestProfile()
		wantSource := cloneTestProfile(source)
		want := cloneTestProfile(got)
		want.NInner *= 2
		for i, n := range want.N {
			want.N[i] = 2 * n
			if n >= 2 {
				want.V2Var[i] *= float32(2*(n-1)) / float32(2*n-1)
			} else if n == 1 {
				want.V2Var[i] = 0
			}
		}
		got.Merge(source, nil)
		checkProfile(t, got, want)
		checkProfile(t, source, wantSource)
	})
	for _, tc := range []struct {
		name   string
		change func(*RadialProfile)
	}{
		{name: "position", change: func(p *RadialProfile) { p.X0[0] = 1 }},
		{name: "velocity", change: func(p *RadialProfile) { p.V0[1] = 1 }},
		{name: "minimum", change: func(p *RadialProfile) { p.LogRMin = 1 }},
		{name: "spacing", change: func(p *RadialProfile) { p.DLogR = 2 }},
		{name: "count length", change: func(p *RadialProfile) { p.N = p.N[:3] }},
		{name: "mean length", change: func(p *RadialProfile) { p.V2Mean = p.V2Mean[:3] }},
		{name: "variance length", change: func(p *RadialProfile) { p.V2Var = p.V2Var[:3] }},
		{name: "all lengths", change: func(p *RadialProfile) {
			p.N, p.V2Mean, p.V2Var = p.N[:3], p.V2Mean[:3], p.V2Var[:3]
		}},
	} {
		for _, receiver := range []bool{false, true} {
			t.Run(fmt.Sprintf("Merge.4/%s/receiver=%t", tc.name, receiver), func(t *testing.T) {
				got, source := populatedTestProfile(), populatedTestProfile()
				if receiver {
					tc.change(got)
				} else {
					tc.change(source)
				}
				want, wantSource := cloneTestProfile(got), cloneTestProfile(source)
				profilePanic(t, func() { got.Merge(source, nil) })
				checkProfile(t, got, want)
				checkProfile(t, source, wantSource)
			})
		}
	}
	for _, tc := range []struct {
		name  string
		inner bool
	}{
		{name: "bin"},
		{name: "inner", inner: true},
	} {
		t.Run("Merge.6/"+tc.name, func(t *testing.T) {
			got, source := populatedTestProfile(), populatedTestProfile()
			if tc.inner {
				got.NInner = math.MaxUint32
			} else {
				got.N[1] = math.MaxUint32
			}
			want, wantSource := cloneTestProfile(got), cloneTestProfile(source)
			profilePanic(t, func() { got.Merge(source, nil) })
			checkProfile(t, got, want)
			checkProfile(t, source, wantSource)
		})
	}
}

// Phi.1: Check analytic single-bin edge potentials in all three modes.
// Phi.2: Compare several bins with independent shell summation/superposition.
// Phi.3: Check inner-only mass and an empty profile.
// Phi.4: Check total mass at the outer edge and linear mass scaling.
// Phi.5: Compare thin uniform shells with a rational-arithmetic reference.
// Phi.6: Reuse scratch and output buffers without invalidating results.
// Phi.7: Reject unknown modes.
func TestProfilePhi(t *testing.T) {
	const mp = 1e6
	const g = GCosmo * mp
	for _, tc := range []struct {
		mode string
		want []float64
	}{
		{mode: "inner", want: []float64{-2 * g, -g / 5}},
		{mode: "outer", want: []float64{-g / 5, -g / 5}},
		{mode: "uniform", want: []float64{-11 * g / 37, -g / 5}},
	} {
		t.Run("Phi.1/"+tc.mode, func(t *testing.T) {
			p := emptyTestProfile(1, 10, 1)
			p.N[0] = 2
			got := p.Phi(mp, tc.mode, nil)
			profileValues(t, "single-bin "+tc.mode, got, tc.want, 1e-12)
		})
	}
	for _, mode := range []string{"inner", "outer", "uniform"} {
		t.Run("Phi.2/"+mode, func(t *testing.T) {
			p := populatedTestProfile()
			got := p.Phi(mp, mode, nil)
			want := directProfilePhi(p, mp, mode)
			profileValues(t, "shell sum "+mode, got, want, 1e-12)
			sum := make([]float64, len(want))
			for bin := -1; bin < len(p.N); bin++ {
				part := emptyTestProfile(1, 10000, 4)
				if bin < 0 {
					part.NInner = p.NInner
				} else {
					part.N[bin] = p.N[bin]
				}
				phi := part.Phi(mp, mode, nil)
				for i := range sum {
					sum[i] += phi[i]
				}
			}
			profileValues(t, "superposition "+mode, got, sum, 1e-12)
		})
	}
	for _, tc := range []struct {
		name  string
		inner uint32
	}{
		{name: "empty"},
		{name: "inner mass", inner: 7},
	} {
		t.Run("Phi.3/"+tc.name, func(t *testing.T) {
			p := emptyTestProfile(1, 100, 2)
			p.NInner = tc.inner
			want := []float64{-g * float64(tc.inner), -g * float64(tc.inner) / 10, -g * float64(tc.inner) / 100}
			for _, mode := range []string{"inner", "outer", "uniform"} {
				got := p.Phi(mp, mode, nil)
				profileValues(t, tc.name+" "+mode, got, want, 1e-12)
			}
		})
	}
	for _, mode := range []string{"inner", "outer", "uniform"} {
		t.Run("Phi.4/"+mode, func(t *testing.T) {
			p := populatedTestProfile()
			got := p.Phi(mp, mode, nil)
			want := directProfilePhi(p, mp, mode)
			profileValues(t, "mass normalization", got, want, 1e-12)
			total := uint64(p.NInner)
			for _, count := range p.N {
				total += uint64(count)
			}
			r := math.Pow(10, p.LogRMin+float64(len(p.N))*p.DLogR)
			profileValues(t, "outer point source", got[len(got)-1:], []float64{-g * float64(total) / r}, 1e-12)
			for _, scale := range []float64{0, 0.25, 3} {
				for i := range want {
					want[i] = got[i] * scale
				}
				profileValues(t, fmt.Sprintf("mass scale %g", scale), p.Phi(mp*scale, mode, nil), want, 1e-12)
			}
		})
	}
	for _, width := range []float64{1e-4, 1e-8, 1e-12} {
		t.Run(fmt.Sprintf("Phi.5/width=%g", width), func(t *testing.T) {
			p := emptyTestProfile(1, 1+width, 1)
			p.N[0] = 3
			got := p.Phi(mp, "uniform", nil)
			want := directProfilePhi(p, mp, "uniform")
			profileValues(t, "thin uniform shell", got, want, 2e-14)
		})
	}
	for _, scale := range []float64{1e-160, 1e160} {
		t.Run(fmt.Sprintf("Phi.5/radius scale=%g", scale), func(t *testing.T) {
			p := emptyTestProfile(scale, 2*scale, 1)
			p.N[0] = 3
			got := p.Phi(mp, "uniform", nil)
			want := directProfilePhi(p, mp, "uniform")
			profileValues(t, "scaled uniform shell", got, want, 2e-14)
		})
	}
	for _, tc := range profileOutputs() {
		t.Run("Phi.6/"+tc.name, func(t *testing.T) {
			p := populatedTestProfile()
			var pbuf *RadialProfileBuffer
			if tc.workspace != nil {
				pbuf = tc.workspace()
			}
			buf := make([]float64, tc.length, tc.capacity)
			var optional [][]float64
			if tc.supply {
				optional = [][]float64{buf}
			}
			got := p.Phi(mp, "uniform", pbuf, optional...)
			want := directProfilePhi(p, mp, "uniform")
			profileValues(t, "buffered Phi", got, want, 1e-12)
			checkProfileOutput(t, got, buf, tc.supply)
			saved := slices.Clone(got)
			other := emptyTestProfile(1, 100, 2)
			other.Phi(mp, "inner", pbuf)
			profileValues(t, "Phi survives scratch reuse", got, saved, 0)
		})
	}
	for _, mode := range []string{"", "bad", "Uniform"} {
		t.Run("Phi.7/"+mode, func(t *testing.T) {
			p := emptyTestProfile(1, 10, 1)
			profilePanic(t, func() { p.Phi(mp, mode, nil) })
		})
	}
}

// Interpolate.1: Recover affine radial functions with signed values.
// Interpolate.2: Return tabulated values at internal edges and endpoints.
// Interpolate.3: Return NaN outside the grid and for NaN radii.
// Interpolate.4: Account for a nonzero profile center.
// Interpolate.5: Accept empty positions and reject incorrect y lengths.
// Interpolate.6: Reuse scratch and output without invalidating results.
func TestProfileInterpolate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		x       [][3]float32
		y, want []float64
		x0      [3]float64
	}{
		{name: "Interpolate.1/positive", x: [][3]float32{{2, 0, 0}, {0, 5, 0}, {0, 0, 20}}, y: []float64{5, 23, 203}, want: []float64{7, 13, 43}},
		{name: "Interpolate.1/negative", x: [][3]float32{{2, 0, 0}, {20, 0, 0}}, y: []float64{-5, -23, -203}, want: []float64{-7, -43}},
		{name: "Interpolate.1/sign change", x: [][3]float32{{5, 0, 0}, {20, 0, 0}}, y: []float64{-4, 5, 95}, want: []float64{0, 15}},
		{name: "Interpolate.2/edges", x: [][3]float32{{1, 0, 0}, {10, 0, 0}, {100, 0, 0}}, y: []float64{7, -3, 11}, want: []float64{7, -3, 11}},
		{name: "Interpolate.2/edge beside NaN", x: [][3]float32{{1, 0, 0}, {10, 0, 0}}, y: []float64{7, -3, math.NaN()}, want: []float64{7, -3}},
		{name: "Interpolate.3/outside", x: [][3]float32{{0, 0, 0}, {math.Nextafter32(1, 0), 0, 0}, {math.Nextafter32(100, 200), 0, 0}, {float32(math.Inf(1)), 0, 0}, {float32(math.NaN()), 0, 0}}, y: []float64{1, 2, 3}, want: []float64{math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()}},
		{name: "Interpolate.4/translated", x0: [3]float64{10, -2, 1}, x: [][3]float32{{13, 2, 1}, {10, -2, 21}}, y: []float64{5, 23, 203}, want: []float64{13, 43}},
		{name: "Interpolate.4/conversion before subtraction", x0: [3]float64{16777217}, x: [][3]float32{{16777220, 0, 0}}, y: []float64{5, 23, 203}, want: []float64{9}},
		{name: "Interpolate.5/empty", y: []float64{1, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := emptyTestProfile(1, 100, 2)
			p.X0 = tc.x0
			got := p.Interpolate(tc.y, tc.x, nil)
			profileValues(t, tc.name, got, tc.want, 1e-12)
		})
	}
	for _, n := range []int{0, 2, 4} {
		t.Run(fmt.Sprintf("Interpolate.5/y length=%d", n), func(t *testing.T) {
			p := emptyTestProfile(1, 100, 2)
			profilePanic(t, func() { p.Interpolate(make([]float64, n), [][3]float32{{2, 0, 0}}, nil) })
		})
	}
	for _, tc := range profileOutputs() {
		t.Run("Interpolate.6/"+tc.name, func(t *testing.T) {
			p := emptyTestProfile(1, 100, 2)
			x := [][3]float32{{1, 0, 0}, {2, 0, 0}, {10, 0, 0}, {20, 0, 0}, {100, 0, 0}}
			y := []float64{5, 23, 203}
			want := []float64{5, 7, 23, 43, 203}
			var pbuf *RadialProfileBuffer
			if tc.workspace != nil {
				pbuf = tc.workspace()
			}
			buf := make([]float64, tc.length, tc.capacity)
			var optional [][]float64
			if tc.supply {
				optional = [][]float64{buf}
			}
			got := p.Interpolate(y, x, pbuf, optional...)
			profileValues(t, "buffered Interpolate", got, want, 1e-12)
			checkProfileOutput(t, got, buf, tc.supply)
			saved := slices.Clone(got)
			other := emptyTestProfile(0.1, 100, 3)
			other.Interpolate([]float64{1, 2, 3, 4}, x, pbuf)
			profileValues(t, "Interpolate survives scratch reuse", got, saved, 0)
		})
	}
}

// Test fixtures and independent reference calculations. These do not invoke
// any RadialProfile methods, so stub failures stay local to each operation.
func emptyTestProfile(lo, hi float64, n int) *RadialProfile {
	p := &RadialProfile{
		LogRMin: math.Log10(lo),
		DLogR:   (math.Log10(hi) - math.Log10(lo)) / float64(n),
		N:       make([]uint32, n),
		V2Mean:  make([]float32, n),
		V2Var:   make([]float32, n),
	}
	for i := range p.N {
		p.V2Mean[i], p.V2Var[i] = float32(math.NaN()), float32(math.NaN())
	}
	return p
}

func populatedTestProfile() *RadialProfile {
	p := emptyTestProfile(1, 10000, 4)
	p.NInner = 2
	p.N = []uint32{3, 1, 0, 2}
	p.V2Mean = []float32{2, 9, float32(math.NaN()), 5}
	p.V2Var = []float32{1, float32(math.NaN()), float32(math.NaN()), 2}
	return p
}

func cloneTestProfile(p *RadialProfile) *RadialProfile {
	out := *p
	out.N, out.V2Mean, out.V2Var = slices.Clone(p.N), slices.Clone(p.V2Mean), slices.Clone(p.V2Var)
	return &out
}

func dirtyProfileBuffer() *RadialProfileBuffer {
	return &RadialProfileBuffer{
		Ints:   [][]int64{{9, 9, 9, 9}, {9, 9, 9, 9}},
		Floats: [][]float64{{9, 9, 9, 9}, {9, 9, 9, 9}},
	}
}

func profileParticles() ([][3]float32, [][3]float32) {
	return [][3]float32{
		{0, 0, 0}, {2, 0, 0}, {3, 0, 0}, {4, 0, 0},
		{20, 0, 0}, {30, 0, 0}, {2000, 0, 0}, {20000, 0, 0},
	}, [][3]float32{
		{8, 0, 0}, {1, 2, 0}, {2, 3, 0}, {4, 1, 0},
		{0, 3, 0}, {2, 1, 0}, {1, 1, 1}, {9, 9, 9},
	}
}

func speedTestProfile(values []float64) *RadialProfile {
	p := emptyTestProfile(1, 10, 1)
	p.N[0] = uint32(len(values))
	p.V2Mean[0], p.V2Var[0] = twoPassMoments(values)
	return p
}

func twoPassMoments(values []float64) (float32, float32) {
	if len(values) == 0 {
		return float32(math.NaN()), float32(math.NaN())
	}
	mean := 0.0
	for _, value := range values {
		mean += value
	}
	mean /= float64(len(values))
	if len(values) == 1 {
		return float32(mean), float32(math.NaN())
	}
	m2 := 0.0
	for _, value := range values {
		m2 += (value - mean) * (value - mean)
	}
	return float32(mean), float32(m2 / float64(len(values)-1))
}

func directTestProfile(base *RadialProfile, x, v [][3]float32) *RadialProfile {
	p := cloneTestProfile(base)
	clear(p.N)
	p.NInner = 0
	values := make([][]float64, len(p.N))
	for i := range x {
		r2, v2 := 0.0, 0.0
		for dim := range 3 {
			dx := float64(x[i][dim]) - p.X0[dim]
			dv := float64(v[i][dim]) - p.V0[dim]
			r2 += dx * dx
			v2 += dv * dv
		}
		r := math.Sqrt(r2)
		if r <= math.Pow(10, p.LogRMin) {
			p.NInner++
			continue
		}
		// Search physical upper edges directly, independently of log indexing.
		for bin := range p.N {
			upper := math.Pow(10, p.LogRMin+float64(bin+1)*p.DLogR)
			if r <= upper {
				p.N[bin]++
				values[bin] = append(values[bin], v2)
				break
			}
		}
	}
	for i := range p.N {
		p.V2Mean[i], p.V2Var[i] = twoPassMoments(values[i])
	}
	return p
}

// Human note: this was vry clever to do and I wouldn't have thought of it
// on my own. All hail our machine overlords.

// Use rational arithmetic on the floating-point edge values to evaluate the
// unsimplified shell integral without cancellation in thin-bin references.
func uniformShellWeight(a, b float64) float64 {
	aRat, bRat := new(big.Rat).SetFloat64(a), new(big.Rat).SetFloat64(b)
	a2 := new(big.Rat).Mul(aRat, aRat)
	b2 := new(big.Rat).Mul(bRat, bRat)
	a3 := new(big.Rat).Mul(a2, aRat)
	b3 := new(big.Rat).Mul(b2, bRat)
	numerator := new(big.Rat).Sub(b2, a2)
	denominator := new(big.Rat).Sub(b3, a3)
	weight := new(big.Rat).Quo(numerator, denominator)
	weight.Mul(weight, big.NewRat(3, 2))
	out, _ := weight.Float64()
	return out
}

func directProfilePhi(p *RadialProfile, mp float64, mode string) []float64 {
	edges := make([]float64, len(p.N)+1)
	for i := range edges {
		edges[i] = math.Pow(10, p.LogRMin+float64(i)*p.DLogR)
	}
	out := make([]float64, len(edges))
	for j, r := range edges {
		out[j] = -GCosmo * mp * float64(p.NInner) / r
		for i, count := range p.N {
			q := 1 / r
			if i >= j {
				switch mode {
				case "inner":
					q = 1 / edges[i]
				case "outer":
					q = 1 / edges[i+1]
				case "uniform":
					q = uniformShellWeight(edges[i], edges[i+1])
				default:
					panic("invalid reference mode")
				}
			}
			out[j] -= GCosmo * mp * float64(count) * q
		}
	}
	return out
}

func invalidProfileBounds() []struct {
	name   string
	lo, hi float64
	n      int
} {
	return []struct {
		name   string
		lo, hi float64
		n      int
	}{
		{name: "zero minimum", lo: 0, hi: 10, n: 2},
		{name: "negative minimum", lo: -1, hi: 10, n: 2},
		{name: "negative maximum", lo: 1, hi: -10, n: 2},
		{name: "equal", lo: 1, hi: 1, n: 2},
		{name: "reversed", lo: 10, hi: 1, n: 2},
		{name: "infinite minimum", lo: math.Inf(1), hi: 10, n: 2},
		{name: "infinite maximum", lo: 1, hi: math.Inf(1), n: 2},
		{name: "NaN minimum", lo: math.NaN(), hi: 10, n: 2},
		{name: "NaN maximum", lo: 1, hi: math.NaN(), n: 2},
		{name: "zero bins", lo: 1, hi: 10},
		{name: "negative bins", lo: 1, hi: 10, n: -1},
	}
}

func profileOutputs() []struct {
	name             string
	workspace        func() *RadialProfileBuffer
	supply           bool
	length, capacity int
} {
	return []struct {
		name             string
		workspace        func() *RadialProfileBuffer
		supply           bool
		length, capacity int
	}{
		{name: "nil"},
		{name: "fresh", workspace: func() *RadialProfileBuffer { return &RadialProfileBuffer{} }},
		{name: "dirty", workspace: dirtyProfileBuffer},
		{name: "output reuse", workspace: dirtyProfileBuffer, supply: true, length: 1, capacity: 8},
		{name: "output grow", workspace: dirtyProfileBuffer, supply: true, length: 1, capacity: 1},
		{name: "nil output", supply: true},
	}
}

func profilePanic(t *testing.T, operation func()) {
	t.Helper()
	defer func() {
		got := recover()
		// A stub panic must never count as successful input validation.
		if fmt.Sprint(got) == "NYI" {
			t.Fatal("operation reached NYI stub; validation is not implemented")
		}
		// Each caller specifies an input that must be rejected.
		if got == nil {
			t.Fatal("invalid profile operation: got no panic, want panic")
		}
	}()
	operation()
}

func checkProfileScratch(t *testing.T, got *RadialProfileBuffer, ints, floats []int) {
	t.Helper()
	// Outer lengths must match the requested numbers of buffers.
	if len(got.Ints) != len(ints) || len(got.Floats) != len(floats) {
		t.Fatalf("Resize(%v, %v): got outer lengths (%d, %d)", ints, floats, len(got.Ints), len(got.Floats))
	}
	for i, n := range ints {
		// This integer buffer must have the requested length and zero contents.
		if !slices.Equal(got.Ints[i], make([]int64, n)) {
			t.Errorf("Resize integer buffer %d: got %v, want %d zeros", i, got.Ints[i], n)
		}
	}
	for i, n := range floats {
		profileValues(t, fmt.Sprintf("Resize float buffer %d", i), got.Floats[i], make([]float64, n), 0)
	}
}

func checkProfile(t *testing.T, got, want *RadialProfile) {
	t.Helper()
	// A constructor must return a usable profile.
	if got == nil {
		t.Fatal("profile: got nil, want initialized profile")
	}
	// Centers, counts, and array lengths are exact contract values.
	if got.X0 != want.X0 || got.V0 != want.V0 || got.NInner != want.NInner || !slices.Equal(got.N, want.N) {
		t.Errorf("profile metadata: got centers %v/%v, NInner %d, N %v; want %v/%v, %d, %v", got.X0, got.V0, got.NInner, got.N, want.X0, want.V0, want.NInner, want.N)
	}
	profileValues(t, "radial grid", []float64{got.LogRMin, got.DLogR}, []float64{want.LogRMin, want.DLogR}, 1e-14)
	profileValues(t, "squared-speed mean", float64Values(got.V2Mean), float64Values(want.V2Mean), 2e-6)
	profileValues(t, "squared-speed sample variance", float64Values(got.V2Var), float64Values(want.V2Var), 2e-6)
}

func float64Values(values []float32) []float64 {
	out := make([]float64, len(values))
	for i, value := range values {
		out[i] = float64(value)
	}
	return out
}

func profileValues(t *testing.T, behavior string, got, want []float64, tolerance float64) {
	t.Helper()
	// Different lengths prevent elementwise comparison.
	if len(got) != len(want) {
		t.Fatalf("%s: got length %d (%v), want length %d (%v)", behavior, len(got), got, len(want), want)
	}
	for i := range want {
		if math.IsNaN(want[i]) {
			// Empty/undefined statistics and excluded positions must remain NaN.
			if !math.IsNaN(got[i]) {
				t.Errorf("%s entry %d: got %g, want NaN", behavior, i, got[i])
			}
			continue
		}
		// Zero references use absolute tolerance for cancellation roundoff.
		scale := math.Abs(want[i])
		if scale == 0 {
			scale = 1
		}
		// Finite expected values require a finite result within tolerance.
		if math.IsNaN(got[i]) || math.IsInf(got[i], 0) ||
			math.Abs(got[i]-want[i]) > tolerance*scale {
			t.Errorf("%s entry %d: got %.17g, want %.17g (tolerance %g; absolute at zero)", behavior, i, got[i], want[i], tolerance)
		}
	}
}

func checkProfileOutput(t *testing.T, got, buf []float64, supplied bool) {
	t.Helper()
	// Sufficient caller capacity must be reused for the returned output.
	if supplied && cap(buf) >= len(got) && len(got) != 0 && &got[0] != &buf[:cap(buf)][0] {
		t.Fatal("profile output replaced a supplied buffer with sufficient capacity")
	}
}

// AI-GENERATED-END
