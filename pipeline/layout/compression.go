package layout

import (
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"
)

type CompressableData interface {
	// AI-GENERATED-BEGIN: v=1; task="layout-compression-types"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~int8 | ~int16 | ~int32 | ~int64
	// AI-GENERATED-END
}

type CompressionTypeFlag uint8

const (
	Uint8 CompressionTypeFlag = iota
	Uint16
	// AI-GENERATED-BEGIN: v=1; task="layout-compression-types"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	Uint32
	Uint64
	Int8
	Int16
	Int32
	Int64
	// AI-GENERATED-END
)

type CompressionMethodFlag uint8

const (
	// NaiveCompression converts the data to []byte and compresses it directly.
	NaiveCompression CompressionMethodFlag = iota
	// TransposeCompression transposes the data into separate []byte arrays for
	// each byte of the datatype. These are compressed separately.
	TransposeCompression
	// DeltaTranspose performs a delta encoding on the data prior to
	// transposition. All differences between adjacdent elements must be
	// representable as int64 values.
	DeltaTransposeCompression
)

// Compress compresses the data in an array in into the given Writer.
func Compress[D CompressableData](method CompressionMethodFlag, in []D, out io.Writer) error {
	// AI-GENERATED-BEGIN: v=1; task="layout-compress"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	if method > DeltaTransposeCompression {
		return fmt.Errorf("unknown compression method %d", method)
	}
	typeFlag, width, signed := compressionType[D]()
	var c int64
	if method == DeltaTransposeCompression {
		for i := 1; i < len(in); i++ {
			d, err := compressionDifference(uint64(in[i]), uint64(in[i-1]), signed)
			if err != nil {
				return fmt.Errorf("delta at index %d: %w", i, err)
			}
			if i == 1 || d < c {
				c = d
			}
		}
	}

	header := []byte{byte(method), byte(typeFlag)}
	if method == DeltaTransposeCompression {
		header = binary.LittleEndian.AppendUint64(header, uint64(c))
	}
	header = binary.LittleEndian.AppendUint64(header, uint64(len(in)))
	if n, err := out.Write(header); err != nil {
		return err
	} else if n != len(header) {
		return io.ErrShortWrite
	}

	planes, size := width, len(in)
	if method == NaiveCompression {
		if len(in) > math.MaxInt/width {
			return fmt.Errorf("input byte count overflows int")
		}
		planes, size = 1, len(in)*width
	}
	data := make([]byte, size)
	for plane := 0; plane < planes; plane++ {
		for i, x := range in {
			value := uint64(x)
			if method == DeltaTransposeCompression && i > 0 {
				// Unsigned subtraction supplies the specified modular residual.
				value -= uint64(in[i-1]) + uint64(c)
			}
			if method == NaiveCompression {
				for b := 0; b < width; b++ {
					data[i*width+b] = byte(value >> (8 * b))
				}
			} else {
				data[i] = byte(value >> (8 * plane))
			}
		}
		stream := gzip.NewWriter(out)
		if _, err := stream.Write(data); err != nil {
			stream.Close()
			return err
		}
		if err := stream.Close(); err != nil {
			return err
		}
	}
	return nil
	// AI-GENERATED-END
}

// Decompress decompresses the data from a Reader into an array of the correct
// size.
func Decompress[D CompressableData](in io.Reader, outBuf ...[]D) ([]D, error) {
	// AI-GENERATED-BEGIN: v=1; task="layout-decompress"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
	var flags [2]byte
	if _, err := io.ReadFull(in, flags[:]); err != nil {
		return nil, err
	}
	method := CompressionMethodFlag(flags[0])
	if method > DeltaTransposeCompression {
		return nil, fmt.Errorf("unknown compression method %d", method)
	}
	typeFlag, width, _ := compressionType[D]()
	if flags[1] > byte(Int64) {
		return nil, fmt.Errorf("unknown compression type %d", flags[1])
	}
	if flags[1] != byte(typeFlag) {
		return nil, fmt.Errorf("stored type %d does not match output type %d",
			flags[1], typeFlag)
	}
	var c, count int64
	if method == DeltaTransposeCompression {
		if err := binary.Read(in, binary.LittleEndian, &c); err != nil {
			return nil, err
		}
	}
	if err := binary.Read(in, binary.LittleEndian, &count); err != nil {
		return nil, err
	}
	if count < 0 || uint64(count) > uint64(math.MaxInt/width) {
		return nil, fmt.Errorf("invalid element count %d", count)
	}
	n := int(count)
	var out []D
	if len(outBuf) > 0 {
		out = outBuf[0]
	}
	out = slices.Grow(out, max(0, n-len(out)))[:n]
	clear(out)

	planes, size := width, n
	if method == NaiveCompression {
		planes, size = 1, n*width
	}
	data := make([]byte, size)
	reader := compressionReader{in}
	for plane := 0; plane < planes; plane++ {
		stream, err := gzip.NewReader(reader)
		if err != nil {
			return nil, err
		}
		stream.Multistream(false)
		_, readErr := io.ReadFull(stream, data)
		if readErr == nil {
			// Read through the trailer to check the size and checksum.
			var extra [1]byte
			got, err := io.ReadFull(stream, extra[:])
			if got != 0 || err != io.EOF {
				if err == nil || err == io.EOF {
					err = fmt.Errorf("gzip member exceeds expected size %d", size)
				}
				readErr = err
			}
		}
		stream.Close()
		if readErr != nil {
			return nil, readErr
		}
		for i := range out {
			if method == NaiveCompression {
				var value uint64
				for b := 0; b < width; b++ {
					value |= uint64(data[i*width+b]) << (8 * b)
				}
				out[i] = D(value)
			} else {
				out[i] |= D(uint64(data[i]) << (8 * plane))
			}
		}
	}
	if method == DeltaTransposeCompression {
		for i := 1; i < len(out); i++ {
			out[i] = D(uint64(out[i-1]) + uint64(c) + uint64(out[i]))
		}
	}
	return out, nil
	// AI-GENERATED-END
}

// AI-GENERATED-BEGIN: v=1; task="layout-compression-helpers"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
func compressionType[D CompressableData]() (CompressionTypeFlag, int, bool) {
	t := reflect.TypeFor[D]()
	var flag CompressionTypeFlag
	switch t.Kind() {
	case reflect.Uint8:
		flag = Uint8
	case reflect.Uint16:
		flag = Uint16
	case reflect.Uint32:
		flag = Uint32
	case reflect.Uint64:
		flag = Uint64
	case reflect.Int8:
		flag = Int8
	case reflect.Int16:
		flag = Int16
	case reflect.Int32:
		flag = Int32
	case reflect.Int64:
		flag = Int64
	}
	return flag, int(t.Size()), flag >= Int8
}

func compressionDifference(a, b uint64, signed bool) (int64, error) {
	if signed {
		// Map signed ordering onto unsigned ordering without changing distances.
		a ^= uint64(1) << 63
		b ^= uint64(1) << 63
	}
	if a >= b {
		if a-b > math.MaxInt64 {
			return 0, fmt.Errorf("difference exceeds int64 range")
		}
		return int64(a - b), nil
	}
	if b-a > uint64(1)<<63 {
		return 0, fmt.Errorf("difference exceeds int64 range")
	}
	return -int64(b - a), nil
}

// Implement ReadByte without buffering beyond a gzip member's boundary.
// gzip uses this interface to avoid consuming bytes belonging to the next member.
type compressionReader struct {
	io.Reader
}

func (r compressionReader) ReadByte() (byte, error) {
	var b [1]byte
	_, err := io.ReadFull(r.Reader, b[:])
	return b[0], err
}

// AI-GENERATED-END
