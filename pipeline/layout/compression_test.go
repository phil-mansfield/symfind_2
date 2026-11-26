package layout

import (
	"bytes"
	"math"
	"slices"
	"testing"
)

// AI-GENERATED-BEGIN: v=1; task="layout-compression-tests"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
func TestRoundTrip(t *testing.T) {
	type particleID int64
	t.Run("uint8", roundTrip[uint8])
	t.Run("uint16", roundTrip[uint16])
	t.Run("uint32", roundTrip[uint32])
	t.Run("uint64", roundTrip[uint64])
	t.Run("int8", roundTrip[int8])
	t.Run("int16", roundTrip[int16])
	t.Run("int32", roundTrip[int32])
	t.Run("int64", roundTrip[int64])
	t.Run("defined", roundTrip[particleID])
}

func roundTrip[D CompressableData](t *testing.T) {
	t.Helper()
	// Converting runtime values exercises every byte of signed and unsigned
	// types, including a residual that wraps for uint8.
	values := []int64{255, 0, 255, 32769, 123456789, math.MaxInt64, 17}
	want := make([]D, len(values))
	for i, x := range values {
		want[i] = D(x)
	}
	cases := []struct {
		name string
		in   []D
	}{
		{name: "empty", in: nil},
		{name: "singleton", in: want[:1]},
		{name: "irregular", in: want},
	}
	methods := []CompressionMethodFlag{
		NaiveCompression, TransposeCompression, DeltaTransposeCompression,
	}
	for _, test := range cases {
		for _, method := range methods {
			in := slices.Clone(test.in)
			before := slices.Clone(in)
			var encoded bytes.Buffer
			if err := Compress(method, in, &encoded); err != nil {
				// Compression must accept each round-trip input.
				t.Fatalf("%s: Compress(%d, %v): %v", test.name, method, in, err)
			}
			if !slices.Equal(in, before) {
				// Compression must preserve the input.
				t.Errorf("Compress(%d) changed input: got %v, want %v",
					method, in, before)
			}
			got, err := Decompress[D](&encoded)
			if err != nil || !slices.Equal(got, in) {
				// Decompression must recover the original values.
				t.Errorf("%s: round trip(%d, %v): got %v, error %v; want %v",
					test.name, method, in, got, err, in)
			}
		}
	}
}

func TestDeltaLimits(t *testing.T) {
	signed := []struct {
		in      []int64
		wantErr bool
	}{
		{in: []int64{0, math.MaxInt64}},
		{in: []int64{0, math.MinInt64}},
		{in: []int64{-1, math.MaxInt64}, wantErr: true},
		{in: []int64{1, math.MinInt64}, wantErr: true},
	}
	for _, test := range signed {
		checkDelta(t, test.in, test.wantErr)
	}
	unsigned := []struct {
		in      []uint64
		wantErr bool
	}{
		{in: []uint64{0, math.MaxInt64}},
		{in: []uint64{uint64(1) << 63, 0}},
		{in: []uint64{0, uint64(1) << 63}, wantErr: true},
		{in: []uint64{uint64(1)<<63 + 1, 0}, wantErr: true},
		{in: []uint64{math.MaxUint64 - 3, math.MaxUint64, math.MaxUint64 - 1}},
	}
	for _, test := range unsigned {
		checkDelta(t, test.in, test.wantErr)
	}
}

func checkDelta[D CompressableData](t *testing.T, in []D, wantErr bool) {
	t.Helper()
	var encoded bytes.Buffer
	err := Compress(DeltaTransposeCompression, in, &encoded)
	if (err != nil) != wantErr {
		// Only unrepresentable adjacent differences should fail compression.
		t.Fatalf("delta Compress(%v): error %v, want error %v", in, err, wantErr)
	}
	if wantErr {
		return
	}
	got, err := Decompress[D](&encoded)
	if err != nil || !slices.Equal(got, in) {
		// Accepted boundary values must round-trip.
		t.Errorf("delta round trip(%v): got %v, error %v; want %v",
			in, got, err, in)
	}
}

func TestBuffers(t *testing.T) {
	want := []int32{12345, -6, 789}
	var encoded bytes.Buffer
	if err := Compress(TransposeCompression, want, &encoded); err != nil {
		// Buffer cases require a valid compressed record.
		t.Fatal("preparing buffer test:", err)
	}
	cases := []struct {
		name  string
		buf   []int32
		reuse bool
	}{
		{name: "nil", buf: nil},
		{name: "grow", buf: make([]int32, 1)},
		{name: "reuse", buf: make([]int32, 0, 3), reuse: true},
		{name: "shrink", buf: []int32{-1, -1, -1, -1}, reuse: true},
	}
	for _, test := range cases {
		got, err := Decompress[int32](bytes.NewReader(encoded.Bytes()), test.buf)
		if err != nil || !slices.Equal(got, want) {
			// Each buffer shape must produce the right length and values.
			t.Fatalf("%s: Decompress: got %v, error %v; want %v",
				test.name, got, err, want)
		}
		if test.reuse && &got[0] != &test.buf[:cap(test.buf)][0] {
			// Sufficient capacity must preserve the backing array.
			t.Errorf("%s: Decompress did not reuse buffer", test.name)
		}
	}
}

func TestFlags(t *testing.T) {
	var encoded bytes.Buffer
	if err := Compress(NaiveCompression, []uint8{12}, &encoded); err != nil {
		// Flag cases require a valid compressed record to modify.
		t.Fatal("preparing flag test:", err)
	}
	cases := []struct {
		name   string
		offset int
		flag   byte
	}{
		{name: "unknown method", offset: 0, flag: 255},
		{name: "unknown type", offset: 1, flag: 255},
		{name: "wrong type", offset: 1, flag: byte(Int8)},
	}
	for _, test := range cases {
		data := bytes.Clone(encoded.Bytes())
		data[test.offset] = test.flag
		if _, err := Decompress[uint8](bytes.NewReader(data)); err == nil {
			// Invalid or mismatched flags must be rejected.
			t.Errorf("%s: Decompress accepted flag %d", test.name, test.flag)
		}
	}
	if err := Compress(255, []uint8{12}, &bytes.Buffer{}); err == nil {
		// The encoder must reject unknown methods too.
		t.Error("Compress accepted method 255")
	}
}

// AI-GENERATED-END
