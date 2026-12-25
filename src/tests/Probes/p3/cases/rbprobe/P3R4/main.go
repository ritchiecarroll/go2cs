// Review probe: the ordinary pointer conversions, timed. The sum goes to stdout, the times to stderr.
package main

import (
	"fmt"
	"os"
	"time"
	"unsafe"
)

type a struct {
	x, y int64
}

type b struct {
	x, y int64
}

func bits(f float64) uint64 { return *(*uint64)(unsafe.Pointer(&f)) }

func asB(p *a) *b { return (*b)(unsafe.Pointer(p)) }

func asBytes(p *int64) *[8]byte { return (*[8]byte)(unsafe.Pointer(p)) }

func asInt(p *uint32) int32 { return *(*int32)(unsafe.Pointer(p)) }

func timed(name string, f func() uint64) uint64 {
	start := time.Now()
	v := f()
	fmt.Fprintf(os.Stderr, "%s ns %d\n", name, time.Since(start).Nanoseconds())
	return v
}

func main() {
	const n = 20000000
	var sum uint64
	sum += timed("float bits", func() uint64 {
		var s uint64
		for i := 0; i < n; i++ {
			s += bits(float64(i)) >> 40
		}
		return s
	})
	sum += timed("struct to struct", func() uint64 {
		var s uint64
		v := a{1, 2}
		for i := 0; i < n; i++ {
			v.x = int64(i)
			s += uint64(asB(&v).x)
		}
		return s
	})
	sum += timed("int64 as bytes", func() uint64 {
		var s uint64
		var v int64
		for i := 0; i < n; i++ {
			v = int64(i)
			s += uint64(asBytes(&v)[0])
		}
		return s
	})
	sum += timed("uint32 as int32", func() uint64 {
		var s uint64
		var v uint32
		for i := 0; i < n; i++ {
			v = uint32(i)
			s += uint64(asInt(&v))
		}
		return s
	})
	fmt.Println(sum)
}
