package main

import (
	"syscall"
	"unsafe"
)

var _ = unsafe.Pointer(nil)
var _ syscall.Errno

func init() {
	syscall.SyscallN(procCloseHandle.Addr(), gh)
}

func (s *holder) close() {
	syscall.SyscallN(procCloseHandle.Addr(), s.h)
}
