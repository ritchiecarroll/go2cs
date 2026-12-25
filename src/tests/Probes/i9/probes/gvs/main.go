package main

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

type P struct {
	A, B uint64
	C    [0]int
	D    uint32
	E    uint32
}

var sinkB byte
var sinkU uint64
var sinkN int

func same(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			fmt.Println(name, "panic", s[:min(60, len(s))])
		}
	}()
	fmt.Println(name, f())
}

func time1(name string, n int, f func()) {
	for i := 0; i < 20000; i++ {
		f()
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	t := time.Now()
	for i := 0; i < n; i++ {
		f()
	}
	d := time.Since(t)
	runtime.ReadMemStats(&b)
	println("T", name, int(d.Nanoseconds()*10/int64(n)), int((b.TotalAlloc-a.TotalAlloc)/uint64(n)))
}

func main() {
	a := [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	m := unsafe.Slice((*int8)(unsafe.Pointer(&a[0])), 8)
	h := unsafe.Slice((*int8)(unsafe.Pointer(&a)), 8)
	same("element of window, &a[0]:", func() string { p := (*[4]int8)(unsafe.Pointer(&m[2])); p[0] = -1; return fmt.Sprint(a) })
	same("element of window, &a:", func() string { p := (*[4]int8)(unsafe.Pointer(&h[2])); p[0] = -2; return fmt.Sprint(a) })

	buf := make([]byte, 1<<16)
	words := make([]uint32, 1<<14)
	arr := new([4096]byte)
	st := new([4096]P)
	k := new(uint64)
	str := string(make([]byte, 4096))
	const N = 300000
	for _, n := range []int{1, 64, 4096} {
		s := fmt.Sprint(n)
		time1("byte-of-bytes/"+s, N, func() { v := unsafe.Slice(&buf[0], n); sinkB += v[n-1] })
		time1("int8-of-bytes/"+s, N, func() { v := unsafe.Slice((*int8)(unsafe.Pointer(&buf[0])), n); sinkB += byte(v[n-1]) })
		time1("uint64-of-bytes/"+s, N, func() { v := unsafe.Slice((*uint64)(unsafe.Pointer(&buf[0])), n); sinkU += v[n-1] })
		time1("byte-of-uint32s/"+s, N, func() { v := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), n); sinkB += v[n-1] })
		time1("byte-of-array/"+s, N, func() { v := unsafe.Slice((*byte)(unsafe.Pointer(arr)), n); sinkB += v[n-1] })
		time1("string-bytes/"+s, N, func() { v := unsafe.Slice(unsafe.StringData(str), n); sinkB += v[n-1] })
	}
	time1("var-as-bytes/8", N, func() { v := unsafe.Slice((*byte)(unsafe.Pointer(k)), 8); sinkB += v[7] })
	p := new(struct{ A, B uint64 })
	time1("struct-as-bytes/16", N, func() { v := unsafe.Slice((*byte)(unsafe.Pointer(p)), 16); sinkB += v[15] })
	ps := make([]struct{ A, B uint64 }, 256)
	time1("structs-as-bytes/4096", N, func() { v := unsafe.Slice((*byte)(unsafe.Pointer(&ps[0])), 4096); sinkB += v[4095] })
	_ = st

	sum := func(v []byte) func() {
		return func() {
			t := 0
			for i := 0; i < len(v); i++ {
				t += int(v[i])
			}
			sinkN += t
		}
	}
	time1("read-4096/plain", 20000, sum(buf[:4096]))
	time1("read-4096/of-uint32s", 20000, sum(unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), 4096)))
	time1("read-4096/of-array", 20000, sum(unsafe.Slice((*byte)(unsafe.Pointer(arr)), 4096)))
	w := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), 4096)
	time1("copy-4096/of-uint32s", 100000, func() { sinkN += copy(buf, w) })
	time1("range-4096/of-uint32s", 20000, func() {
		t := 0
		for _, c := range w {
			t += int(c)
		}
		sinkN += t
	})
}
