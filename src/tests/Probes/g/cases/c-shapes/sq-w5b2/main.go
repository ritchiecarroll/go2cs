package main

import (
	"fmt"
	"unsafe"
)

// sqlite-cs W5b, libc's real shape: libc64.go `RawMem [1<<50 - 1]byte` ("the biggest byte array the runtime can
// handle"), and libc_windows.go Xgetcwd `copy((*RawMem)(unsafe.Pointer(buf))[:], wd)`: a WHOLE slice of a pointer
// cast to that array, then a store through an index of the same cast.
type RawMem [1<<50 - 1]byte

func main() {
	var mem [16]byte
	buf := uintptr(unsafe.Pointer(&mem))
	wd := []byte("hello")
	n := copy((*RawMem)(unsafe.Pointer(buf))[:], wd)
	(*RawMem)(unsafe.Pointer(buf))[len(wd)] = 0
	fmt.Println(n, string(mem[:n]), mem[n])
}
