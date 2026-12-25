package main

import (
	"fmt"
	"unsafe"
)

// sqlite-cs W5b (the S5/S20 slicing family): modernc.org/libc libc_windows.go `copy((*RawMem)(unsafe.Pointer(buf))[:],
// wd)`, a whole slice of a pointer-to-named-array cast. go2cs emitted `(ж<RawMem>)(uintptr)(..).Value[..]`, the cast
// binding to the slice expression's result (CS0021 on uintptr).
type RawMem [16]byte

func main() {
	var mem RawMem
	buf := uintptr(unsafe.Pointer(&mem))
	n := copy((*RawMem)(unsafe.Pointer(buf))[:], "hello")
	fmt.Println(n, string(mem[:n]))
}
