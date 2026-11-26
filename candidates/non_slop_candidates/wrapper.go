//go:build ignore

// AI-GENERATED-BEGIN: v=1; task="Python Candidate bridge"; reviewer="Phil Mansfield"; tool="Codex"; review="approved
package main

/*
#include <stdint.h>
#include <stdlib.h>

typedef struct {
    float *x;
    float *v;
    int64_t *id;
    uint8_t *smooth;
    int64_t n;
} CandidateParticles;

typedef struct {
    double x[3];
    double v[3];
    double m;
    double r50;
    int32_t is_merged;
    int32_t ok;
    char **names;
    CandidateParticles *particles;
    int64_t n_sets;
} CandidateResult;
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"sync"
	"unsafe"

	"github.com/phil-mansfield/symfind_2/candidates"
)

var candidateMu sync.Mutex

func main() {}

func checkedLen(n C.int64_t) int {
	if n < 0 || uint64(n) > uint64(^uint(0)>>1) {
		panic(fmt.Sprintf("invalid array length %d", n))
	}
	return int(n)
}

func readConfig(raw *C.char) *candidates.Config {
	if raw == nil {
		panic("nil candidate config")
	}
	var cfg candidates.Config
	if err := json.Unmarshal([]byte(C.GoString(raw)), &cfg); err != nil {
		panic(fmt.Sprintf("invalid candidate config: %v", err))
	}
	return &cfg
}

func readCores(ptr *C.int64_t, count C.int64_t) []int64 {
	n := checkedLen(count)
	if n > 0 && ptr == nil {
		panic("nil core ID array")
	}
	out := make([]int64, n)
	for i, id := range unsafe.Slice(ptr, n) {
		out[i] = int64(id)
	}
	return out
}

func readParticles(x, v *C.float, id *C.int64_t, smooth *C.uint8_t,
	count C.int64_t) *candidates.Particles {
	n := checkedLen(count)
	if n > int(^uint(0)>>1)/3 {
		panic("particle array length overflows int")
	}
	if n > 0 && (x == nil || v == nil || id == nil || smooth == nil) {
		panic("nil particle array")
	}

	xIn := unsafe.Slice(x, 3*n)
	vIn := unsafe.Slice(v, 3*n)
	idIn := unsafe.Slice(id, n)
	smoothIn := unsafe.Slice(smooth, n)
	out := &candidates.Particles{
		X:      make([][3]float32, n),
		V:      make([][3]float32, n),
		ID:     make([]int64, n),
		Smooth: make([]bool, n),
	}
	for i := range out.ID {
		for dim := range 3 {
			out.X[i][dim] = float32(xIn[3*i+dim])
			out.V[i][dim] = float32(vIn[3*i+dim])
		}
		out.ID[i] = int64(idIn[i])
		out.Smooth[i] = smoothIn[i] != 0
	}
	return out
}

func alloc(count int, size uintptr) unsafe.Pointer {
	if count == 0 {
		return nil
	}
	if size > uintptr(^uint(0)>>1)/uintptr(count) {
		panic("result allocation size overflows int")
	}
	ptr := C.calloc(C.size_t(count), C.size_t(size))
	if ptr == nil {
		panic("candidate result allocation failed")
	}
	return ptr
}

func writeResult(src *candidates.Result) (dst *C.CandidateResult) {
	if src == nil {
		panic("candidate returned a nil result")
	}
	if len(src.Names) != len(src.Particles) {
		panic("candidate result has unequal name and particle set counts")
	}

	dst = (*C.CandidateResult)(alloc(1, unsafe.Sizeof(C.CandidateResult{})))
	defer func() {
		if r := recover(); r != nil {
			freeResult(dst)
			panic(r)
		}
	}()
	for dim := range 3 {
		dst.x[dim] = C.double(src.X[dim])
		dst.v[dim] = C.double(src.V[dim])
	}
	dst.m = C.double(src.M)
	dst.r50 = C.double(src.R50)
	if src.IsMerged {
		dst.is_merged = 1
	}
	if src.Ok {
		dst.ok = 1
	}

	dst.n_sets = C.int64_t(len(src.Names))
	dst.names = (**C.char)(alloc(len(src.Names),
		unsafe.Sizeof((*C.char)(nil))))
	dst.particles = (*C.CandidateParticles)(alloc(len(src.Particles),
		unsafe.Sizeof(C.CandidateParticles{})))
	names := unsafe.Slice(dst.names, len(src.Names))
	sets := unsafe.Slice(dst.particles, len(src.Particles))
	for i, part := range src.Particles {
		n := len(part.ID)
		if len(part.X) != n || len(part.V) != n || len(part.Smooth) != n {
			panic(fmt.Sprintf("candidate particle set %d has unequal lengths", i))
		}
		if n > int(^uint(0)>>1)/3 {
			panic("candidate particle set is too large")
		}
		names[i] = C.CString(src.Names[i])
		if names[i] == nil {
			panic("candidate result name allocation failed")
		}
		sets[i].n = C.int64_t(n)
		sets[i].x = (*C.float)(alloc(3*n, unsafe.Sizeof(C.float(0))))
		sets[i].v = (*C.float)(alloc(3*n, unsafe.Sizeof(C.float(0))))
		sets[i].id = (*C.int64_t)(alloc(n, unsafe.Sizeof(C.int64_t(0))))
		sets[i].smooth = (*C.uint8_t)(alloc(n, unsafe.Sizeof(C.uint8_t(0))))
		xOut := unsafe.Slice(sets[i].x, 3*n)
		vOut := unsafe.Slice(sets[i].v, 3*n)
		idOut := unsafe.Slice(sets[i].id, n)
		smoothOut := unsafe.Slice(sets[i].smooth, n)
		for j := range part.ID {
			for dim := range 3 {
				xOut[3*j+dim] = C.float(part.X[j][dim])
				vOut[3*j+dim] = C.float(part.V[j][dim])
			}
			idOut[j] = C.int64_t(part.ID[j])
			if part.Smooth[j] {
				smoothOut[j] = 1
			}
		}
	}
	return dst
}

func freeResult(res *C.CandidateResult) {
	if res == nil {
		return
	}
	n := int(res.n_sets)
	if res.names != nil {
		for _, name := range unsafe.Slice(res.names, n) {
			C.free(unsafe.Pointer(name))
		}
		C.free(unsafe.Pointer(res.names))
	}
	if res.particles != nil {
		for _, part := range unsafe.Slice(res.particles, n) {
			C.free(unsafe.Pointer(part.x))
			C.free(unsafe.Pointer(part.v))
			C.free(unsafe.Pointer(part.id))
			C.free(unsafe.Pointer(part.smooth))
		}
		C.free(unsafe.Pointer(res.particles))
	}
	C.free(unsafe.Pointer(res))
}

//export CandidateInit
func CandidateInit(name *C.char, id C.int64_t, config *C.char,
	cores *C.int64_t, nCores C.int64_t) (errText *C.char) {
	defer func() {
		if r := recover(); r != nil {
			errText = C.CString(fmt.Sprint(r))
		}
	}()
	candidateMu.Lock()
	defer candidateMu.Unlock()
	candidates.InitCandidate(C.GoString(name), int64(id),
		readConfig(config), readCores(cores, nCores))
	return nil
}

//export CandidateRun
func CandidateRun(name *C.char, id C.int64_t, config *C.char,
	x, v *C.float, particleID *C.int64_t, smooth *C.uint8_t, n C.int64_t,
	errText **C.char) (result *C.CandidateResult) {
	if errText == nil {
		return nil
	}
	*errText = nil
	defer func() {
		if r := recover(); r != nil {
			*errText = C.CString(fmt.Sprint(r))
			result = nil
		}
	}()
	candidateMu.Lock()
	defer candidateMu.Unlock()
	part := readParticles(x, v, particleID, smooth, n)
	res := candidates.RunCandidate(C.GoString(name), int64(id),
		readConfig(config), part)
	return writeResult(res)
}

//export CandidateDelete
func CandidateDelete(name *C.char, id C.int64_t) (errText *C.char) {
	defer func() {
		if r := recover(); r != nil {
			errText = C.CString(fmt.Sprint(r))
		}
	}()
	candidateMu.Lock()
	defer candidateMu.Unlock()
	candidates.DeleteCandidate(C.GoString(name), int64(id))
	return nil
}

//export CandidateValid
func CandidateValid(name *C.char) C.int32_t {
	candidateMu.Lock()
	defer candidateMu.Unlock()
	if candidates.ValidCandidate(C.GoString(name)) {
		return 1
	}
	return 0
}

//export CandidateFreeResult
func CandidateFreeResult(res *C.CandidateResult) {
	freeResult(res)
}

//export CandidateFreeString
func CandidateFreeString(value *C.char) {
	C.free(unsafe.Pointer(value))
}

// AI-GENERATED-END
