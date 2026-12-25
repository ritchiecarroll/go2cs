package main

import (
	"fmt"
	"math"
	"unsafe"
)

// sqlite-cs L1 (linux only): modernc.org/libc's ccgo_linux_amd64.go type-puns floats through anonymous structs, which
// go2cs emitted as raw Go (`Reinterpret<struct{f float64}, …>`, `heap(new struct{…}())`), so libc refused conversion
// with "unresolved dynamic type(s) were emitted as raw Go source". The three shapes below are libc's own.
type Tuint32_t = uint32
type Tuint64_t = uint64

// X__fpclassify's shape: one local of an anonymous struct, filled from a pointer conversion of a composite literal.
func fpclassify(x float64) int32 {
	var e int32
	var u struct {
		Fi [0]Tuint64_t
		Ff float64
	}
	_ = u
	u = *(*struct {
		Fi [0]Tuint64_t
		Ff float64
	})(unsafe.Pointer(&struct{ f float64 }{f: x}))
	e = int32(*(*Tuint64_t)(unsafe.Pointer(&u)) >> int32(52) & uint64(0x7ff))
	return e
}

// Xcopysignf's shape: TWO locals declared together, each written through a pointer to it.
func copysignf(x float32, y float32) float32 {
	var ux, uy struct {
		Fi [0]Tuint32_t
		Ff float32
	}
	_, _ = ux, uy
	ux = *(*struct {
		Fi [0]Tuint32_t
		Ff float32
	})(unsafe.Pointer(&struct{ f float32 }{f: x}))
	uy = *(*struct {
		Fi [0]Tuint32_t
		Ff float32
	})(unsafe.Pointer(&struct{ f float32 }{f: y}))
	*(*Tuint32_t)(unsafe.Pointer(&ux)) &= uint32(0x7fffffff)
	*(*Tuint32_t)(unsafe.Pointer(&ux)) |= *(*Tuint32_t)(unsafe.Pointer(&uy)) & uint32(0x80000000)
	return *(*float32)(unsafe.Pointer(&ux))
}

// Xcbrt's shape: a buffer viewed as an anonymous struct, its address taken through the dereferenced conversion.
func highword(x float64) uint32 {
	var buf [16]byte
	bp := uintptr(unsafe.Pointer(&buf[0]))
	*(*float64)(unsafe.Pointer(bp)) = x
	return uint32(*(*Tuint64_t)(unsafe.Pointer(&*(*struct {
		Fi [0]Tuint64_t
		Ff float64
	})(unsafe.Pointer(bp)))) >> int32(32) & uint64(0x7fffffff))
}

func main() {
	fmt.Println(fpclassify(1.5), fpclassify(0), fpclassify(math.Inf(1)))
	fmt.Println(copysignf(3, -1), copysignf(-2.5, 1))
	fmt.Println(highword(1), highword(-2))
}
