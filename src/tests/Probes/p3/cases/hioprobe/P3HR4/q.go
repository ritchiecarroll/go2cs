package main

import (
	"syscall"
	"unsafe"
)

func assignShort(buf *byte, done *uint32, ov *syscall.Overlapped) bool {
	ok := flag() && first(syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))) != 0
	return ok
}

func argUse(buf *byte, done *uint32, ov *syscall.Overlapped) uintptr {
	return first(syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov))))
}
