package symlib

// AI-GENERATED-BEGIN: v=1; task="implement symlib I/O"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"slices"
)

// diskReader bounds reads and seeks against the actual file length.
type diskReader struct {
	f    *os.File
	size int64
}

func openDisk(path string) *diskReader {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		panic(err)
	}
	return &diskReader{f: f, size: info.Size()}
}

func (r *diskReader) close() {
	if err := r.f.Close(); err != nil {
		panic(err)
	}
}

func (r *diskReader) read(out any) {
	if err := binary.Read(r.f, binary.LittleEndian, out); err != nil {
		panic(fmt.Errorf("read %s: %w", r.f.Name(), err))
	}
}

func (r *diskReader) seek(offset int64) {
	if offset < 0 || offset > r.size {
		panic(fmt.Sprintf("invalid offset %d in %s", offset, r.f.Name()))
	}
	if _, err := r.f.Seek(offset, io.SeekStart); err != nil {
		panic(err)
	}
}

func (r *diskReader) skip(n int64) {
	pos, err := r.f.Seek(0, io.SeekCurrent)
	if err != nil {
		panic(err)
	}
	if n < 0 || n > r.size-pos {
		panic(fmt.Sprintf("truncated %s", r.f.Name()))
	}
	r.seek(pos + n)
}

type diskValue interface {
	int16 | int32 | int64 | uint8 | uint16 | float32 | float64 | [3]float32
}

func readValues[T diskValue](r *diskReader, n int) []T {
	var value T
	size := int64(binary.Size(value))
	pos, err := r.f.Seek(0, io.SeekCurrent)
	if err != nil {
		panic(err)
	}
	if n < 0 || int64(n) > (r.size-pos)/size {
		panic(fmt.Sprintf("invalid count %d in %s", n, r.f.Name()))
	}
	out := make([]T, n)
	r.read(out)
	return out
}

func readInt(r *diskReader) int {
	return int(readValues[int32](r, 1)[0])
}

func readLong(r *diskReader) int {
	n := readValues[int64](r, 1)[0]
	if n < 0 || int64(int(n)) != n {
		panic(fmt.Sprintf("invalid count %d in %s", n, r.f.Name()))
	}
	return int(n)
}

func resize[T any](buf [][]T, n int) []T {
	if len(buf) == 0 {
		return make([]T, n)
	}
	return slices.Grow(buf[0], max(0, n-len(buf[0])))[:n]
}

// Row counts of -1 denote unselected rows. All selected rows, including
// empty rows, share one allocation recovered from the first non-nil buffer.
func resizeRows[T any](buf [][][]T, counts []int) [][]T {
	var storage []T
	if len(buf) > 0 {
		for _, row := range buf[0] {
			if row != nil {
				storage = row
				break
			}
		}
	}
	n := 0
	for _, count := range counts {
		if count > int(^uint(0)>>1)-n {
			panic("particle output size overflows int")
		}
		n += max(0, count)
	}
	if storage == nil {
		storage = make([]T, n)
	} else {
		storage = resize([][]T{storage}, n)
	}
	rows := resize(buf, len(counts))
	clear(rows)
	offset := 0
	for i, count := range counts {
		if count >= 0 {
			rows[i] = storage[offset : offset+count]
			offset += count
		}
	}
	return rows
}

// AI-GENERATED-END
