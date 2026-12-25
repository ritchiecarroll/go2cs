package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

// F: short circuit.
func shortCircuit(buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if flag() && first(syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	}
	return 0
}

