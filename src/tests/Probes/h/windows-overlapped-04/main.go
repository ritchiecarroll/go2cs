package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

type watch struct {
	ov   syscall.Overlapped
	path string
	buf  []byte
}

var sink [][]byte

func main() {
	var filler [][]byte
	for i := 0; i < 2000; i++ {
		filler = append(filler, make([]byte, 128))
	}
	w := &watch{path: "x", buf: make([]byte, 4096)}
	ovA := uintptr(unsafe.Pointer(&w.ov))
	filler = nil
	for round := 0; round < 4; round++ {
		for i := 0; i < 20000; i++ {
			sink = append(sink, make([]byte, 64+i%192))
		}
		sink = nil
		runtime.GC()
	}
	fmt.Println("ov moved:", uintptr(unsafe.Pointer(&w.ov)) != ovA)
	b := uintptr(unsafe.Pointer(&w.buf[0]))
	runtime.GC()
	runtime.GC()
	fmt.Println("buf moved after own address-take:", uintptr(unsafe.Pointer(&w.buf[0])) != b)
}
