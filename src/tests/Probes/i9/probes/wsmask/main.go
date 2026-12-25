package main

import (
	"fmt"
	"os"
	"time"
	"unsafe"
)

const wordSize = int(unsafe.Sizeof(uintptr(0)))

// The shape of gorilla/websocket's word loop: &b[0] is taken, and converted to a number, once per word.
func maskWords(kw uintptr, b []byte) {
	n := (len(b) / wordSize) * wordSize
	for i := 0; i < n; i += wordSize {
		*(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + uintptr(i))) ^= kw
	}
}

// The same loop with the base taken once: one pin, so the registry's share is the difference.
func maskWordsOneBase(kw uintptr, b []byte) {
	n := (len(b) / wordSize) * wordSize
	p := unsafe.Pointer(&b[0])
	for i := 0; i < n; i += wordSize {
		*(*uintptr)(unsafe.Pointer(uintptr(p) + uintptr(i))) ^= kw
	}
}

func sum(b []byte) (s int) {
	for _, v := range b {
		s += int(v)
	}
	return
}

func bench(name string, size int, f func(uintptr, []byte)) {
	best := time.Duration(1 << 62)
	b := make([]byte, size)
	for i := range b {
		b[i] = byte(i)
	}
	for range 5 {
		start := time.Now()
		f(0x0102030401020304, b)
		best = min(best, time.Since(start))
	}
	fmt.Println(name, size, sum(b))
	fmt.Fprintf(os.Stderr, "%-9s %7d bytes  best of 5 %12.3f us  %9.1f ns/word\n", name, size, float64(best.Nanoseconds())/1e3, float64(best.Nanoseconds())/float64(size/wordSize))
}

func main() {
	maskWords(1, make([]byte, 256))
	maskWordsOneBase(1, make([]byte, 256))
	for _, size := range []int{1 << 10, 1 << 12, 1 << 14, 1 << 16, 1 << 18} {
		bench("each-word", size, maskWords)
		bench("one-base", size, maskWordsOneBase)
	}
}
