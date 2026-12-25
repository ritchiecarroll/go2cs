package main

import (
	"fmt"
	"os"
	"time"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }
type Enum int32
type msg struct {
	n    int64
	msgs []*msg
	e    *Enum
}

func (p pointer) add(v pointer) { *(*[]pointer)(p.p) = append(*(*[]pointer)(p.p), v) }

func main() {
	for _, n := range []int{1000, 10000, 20000} {
		x := &msg{}
		f := pointer{unsafe.Pointer(uintptr(unsafe.Pointer(x)) + 8)}
		s := time.Now()
		for i := 0; i < n; i++ {
			f.add(pointer{unsafe.Pointer(&msg{n: int64(i)})})
		}
		a := time.Since(s)
		s = time.Now()
		c := 0
		for i := 0; i < 1000; i++ {
			c += len(*(*[]pointer)(f.p))
		}
		fmt.Fprintf(os.Stderr, "n %d append %.0f ns each, load %.0f ns\n", n, float64(a.Nanoseconds())/float64(n), float64(time.Since(s).Nanoseconds())/1000)
		fmt.Println(len(x.msgs), c)
	}
	x := &msg{}
	s := time.Now()
	k := 0
	for i := 0; i < 1000000; i++ {
		if *(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(x)) + 8)) == nil {
			k++
		}
	}
	fmt.Fprintf(os.Stderr, "nil test %.0f ns\n", float64(time.Since(s).Nanoseconds())/1e6)
	s = time.Now()
	for i := 0; i < 1000000; i++ {
		vp := (**int32)(unsafe.Pointer(uintptr(unsafe.Pointer(x)) + 32))
		if *vp == nil {
			*vp = new(int32)
		}
		**vp++
	}
	fmt.Fprintf(os.Stderr, "enum %.0f ns\n", float64(time.Since(s).Nanoseconds())/1e6)
	fmt.Println(k, *x.e)
}
