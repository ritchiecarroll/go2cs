package main

import (
	"fmt"
	"os"
	"time"
	"unsafe"
)

const wordSize = int(unsafe.Sizeof(uintptr(0)))

// gorilla/websocket's word loop, as in maskBytes: &b[0] taken and converted to a number once per word.
func maskWords(kw uintptr, b []byte) {
	n := (len(b) / wordSize) * wordSize
	for i := 0; i < n; i += wordSize {
		*(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + uintptr(i))) ^= kw
	}
}

func sum(b []byte) (s int) {
	for _, v := range b {
		s += int(v)
	}
	return
}

// One write buffer reused frame after frame, as a stream writer does; the cost per word is read per block of frames,
// so a cost that grows with the frames since the last collection shows as a rising column.
func main() {
	const size, frames, block = 32 << 10, 1200, 100
	b := make([]byte, size)
	for i := range b {
		b[i] = byte(i)
	}
	words := size / wordSize
	for f := 0; f < frames; f += block {
		start := time.Now()
		for k := 0; k < block; k++ {
			maskWords(0x0102030401020304, b)
		}
		el := time.Since(start)
		fmt.Fprintf(os.Stderr, "frames %5d-%5d  %8.1f ns/word\n", f, f+block-1, float64(el.Nanoseconds())/float64(block*words))
	}
	fmt.Println("sum", sum(b))
}
