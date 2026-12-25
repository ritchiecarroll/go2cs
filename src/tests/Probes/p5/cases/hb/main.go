package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

type big struct {
	s string
	n int
}

func main() {
	t := time.Now()
	total := 0
	for i := range 2000000 {
		var b strings.Builder
		b.WriteString("a")
		b.WriteByte(byte(i))
		total += b.Len()
	}
	fmt.Println(total)
	fmt.Fprintln(os.Stderr, "builder", time.Since(t))
	t = time.Now()
	total = 0
	for i := range 2000000 {
		v := big{"x", i}
		total += (*big)(noescape(unsafe.Pointer(&v))).n
	}
	fmt.Println(total)
	fmt.Fprintln(os.Stderr, "noescape struct", time.Since(t))
	t = time.Now()
	total = 0
	for i := range 2000000 {
		v := i
		total += *(*int)(noescape(unsafe.Pointer(&v)))
	}
	fmt.Println(total)
	fmt.Fprintln(os.Stderr, "noescape int", time.Since(t))
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	fmt.Fprintln(os.Stderr, "heap MB", m.HeapAlloc>>20)
}
