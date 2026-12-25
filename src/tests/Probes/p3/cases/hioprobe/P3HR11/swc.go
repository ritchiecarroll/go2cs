package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func swc(h syscall.Handle, ov *syscall.Overlapped) int {
	switch {
	case h == 0:
		r, _, _ := syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov)))
		return int(r)
	}
	return 0
}
