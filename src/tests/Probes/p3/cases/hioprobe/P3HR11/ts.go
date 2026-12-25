package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func ts(h syscall.Handle, ov *syscall.Overlapped, v any) int {
	switch r, _, _ := syscall.SyscallN(procReadFile.Addr(), uintptr(h), 0, 0, 0, uintptr(unsafe.Pointer(ov))); v.(type) {
	case int:
		return int(r)
	}
	return 0
}
