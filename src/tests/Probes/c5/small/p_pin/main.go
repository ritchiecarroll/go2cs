package main

import "fmt"
import (
	"time"
	"unsafe"
)

func main() {
	b := make([]byte, 64)
	t := time.Now()
	n := 0
	for i := 0; i < 40000; i++ {
		p := unsafe.Pointer(&b[0])
		n += int(*(*byte)(p))
	}
	fmt.Println(n, time.Since(t) < 400*time.Millisecond)
}
