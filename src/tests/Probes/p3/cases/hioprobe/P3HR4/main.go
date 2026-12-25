package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var (
	modkernel32 = syscall.NewLazyDLL("kernel32.dll")

	procReadFile    = modkernel32.NewProc("ReadFile")
	procCloseHandle = modkernel32.NewProc("CloseHandle")
	procCancelIoEx  = modkernel32.NewProc("CancelIoEx")
	procWSARecv     = modkernel32.NewProc("WSARecv")
)

var calls int
var bufs [4][8]byte
var hs [4]uintptr

type holder struct{ h uintptr }

func (s *holder) inner() *holder { calls++; return s }

func nextFd() uintptr {
	calls++
	return uintptr(calls)
}

func nextBuf() *byte {
	calls++
	return &bufs[calls%4][0]
}

func nextLen() uint32 {
	calls++
	return 8
}

func flag() bool { calls++; return calls%2 == 0 }

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

// A: handle call, then a pointer argument that is a call, then a scalar call.
func orderA(done *uint32, ov *syscall.Overlapped) uintptr {
	r1, _, _ := syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(nextBuf())), uintptr(nextLen()), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	return r1
}

// B: if-init.
func ifInit(buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if r1, _, _ := syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov))); r1 != 0 {
		return 1
	}
	return 0
}

// C: else-if init.
func elseIfInit(a bool, buf *byte, done *uint32, ov *syscall.Overlapped) int {
	if a {
		return 2
	} else if r1, _, _ := syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov))); r1 != 0 {
		return 1
	}
	return 0
}

// I: return.
func ret(buf *byte, done *uint32, ov *syscall.Overlapped) (uintptr, uintptr, syscall.Errno) {
	return syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), 8, uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
}

// L: handle expression forms.
func forms(f *os.File, s *holder, hp *uintptr, i int, ov *syscall.Overlapped) {
	syscall.SyscallN(procCancelIoEx.Addr(), uintptr(f.Fd()), uintptr(unsafe.Pointer(ov)))
	syscall.SyscallN(procCancelIoEx.Addr(), hs[i], uintptr(unsafe.Pointer(ov)))
	syscall.SyscallN(procCancelIoEx.Addr(), *hp, uintptr(unsafe.Pointer(ov)))
	syscall.SyscallN(procCancelIoEx.Addr(), s.h, uintptr(unsafe.Pointer(ov)))
	syscall.SyscallN(procCancelIoEx.Addr(), s.inner().h, uintptr(unsafe.Pointer(ov)))
	syscall.SyscallN(procCancelIoEx.Addr(), uintptr(syscall.Handle(s.h)), uintptr(unsafe.Pointer(ov)))
	syscall.SyscallN(procCancelIoEx.Addr(), s.h+0, uintptr(unsafe.Pointer(ov)))
}

// N: routine names after the OVERLAPPED.
func recvRoutine(s uintptr, bufsp *byte, n uint32, recvd *uint32, flags *uint32, ov *syscall.Overlapped, croutine *byte) uintptr {
	r1, _, _ := syscall.SyscallN(procWSARecv.Addr(), s, uintptr(unsafe.Pointer(bufsp)), uintptr(n), uintptr(unsafe.Pointer(recvd)), uintptr(unsafe.Pointer(flags)), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(croutine)))
	return r1
}

func recvRoutineOther(s uintptr, bufsp *byte, n uint32, recvd *uint32, flags *uint32, ov *syscall.Overlapped, cb *byte) uintptr {
	r1, _, _ := syscall.SyscallN(procWSARecv.Addr(), s, uintptr(unsafe.Pointer(bufsp)), uintptr(n), uintptr(unsafe.Pointer(recvd)), uintptr(unsafe.Pointer(flags)), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(cb)))
	return r1
}

func recvRoutineFn(s uintptr, bufsp *byte, n uint32, recvd *uint32, flags *uint32, ov *syscall.Overlapped, routineFn uintptr) uintptr {
	r1, _, _ := syscall.SyscallN(procWSARecv.Addr(), s, uintptr(unsafe.Pointer(bufsp)), uintptr(n), uintptr(unsafe.Pointer(recvd)), uintptr(unsafe.Pointer(flags)), uintptr(unsafe.Pointer(ov)), routineFn)
	return r1
}

func main() {
	fmt.Println(orderA, ifInit, elseIfInit, forPost, forCond, shortCircuit, deferClose, goClose, ret, closer, forms, later, recvRoutine, recvRoutineOther, recvRoutineFn)
}
