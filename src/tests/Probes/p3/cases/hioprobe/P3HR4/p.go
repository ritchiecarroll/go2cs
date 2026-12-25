package main

import (
	"syscall"
	"unsafe"
)

func deferRead(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) {
	defer syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	calls++
}

func goRead(h uintptr, buf *byte, done *uint32, ov *syscall.Overlapped) {
	go syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	calls++
}
