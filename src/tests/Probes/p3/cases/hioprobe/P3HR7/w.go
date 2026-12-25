package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func typeSwitchInit(h uintptr) int {
	var x interface{} = h
	switch r, _, _ := syscall.SyscallN(procCloseHandle.Addr(), h); v := x.(type) {
	case uintptr:
		return int(v + r)
	}
	return 0
}
