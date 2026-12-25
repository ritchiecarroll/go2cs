package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modkernel32  = syscall.NewLazyDLL("kernel32.dll")
	procReadFile = modkernel32.NewProc("ReadFile")
)

// The first parameter is a pointer: the fold stops the conversion by name.
func readPtr(hp *syscall.Handle, buf *byte, n uint32, done *uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadFile.Addr(), uintptr(unsafe.Pointer(hp)), uintptr(unsafe.Pointer(buf)), uintptr(n), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func main() {
	fmt.Println(readPtr)
}
