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

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

var fds uintptr

func nextFd() uintptr { fds++; return fds }

func flag() bool { return fds > 0 }

func ifElse(h syscall.Handle, buf *byte, ov *syscall.Overlapped) int {
	if first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), 1, 0, uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	} else {
		return 0
	}
}

func elseIf(h syscall.Handle, buf *byte, ov *syscall.Overlapped) int {
	if h == 0 {
		return 2
	} else if first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), 1, 0, uintptr(unsafe.Pointer(ov)))) != 0 {
		return 1
	}
	return 0
}

func switchTag(h syscall.Handle, buf *byte, ov *syscall.Overlapped) int {
	switch first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), 1, 0, uintptr(unsafe.Pointer(ov)))) {
	case 0:
		return 0
	}
	return 1
}

func forCond(h syscall.Handle, buf *byte, ov *syscall.Overlapped) int {
	n := 0
	for first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), 1, 0, uintptr(unsafe.Pointer(ov)))) != 0 {
		n++
	}
	return n
}

func ret(h syscall.Handle, buf *byte, ov *syscall.Overlapped) uintptr {
	return first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), 1, 0, uintptr(unsafe.Pointer(ov))))
}

func plain(h syscall.Handle, buf *byte, ov *syscall.Overlapped) uintptr {
	r := first(syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), 1, 0, uintptr(unsafe.Pointer(ov))))
	return r
}

func main() {
	fmt.Println(ifElse, elseIf, switchTag, forCond, ret, plain)
}
