package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modws2_32   = syscall.NewLazyDLL("ws2_32.dll")
	modkernel32 = syscall.NewLazyDLL("kernel32.dll")

	procWSARecv               = modws2_32.NewProc("WSARecv")
	procReadDirectoryChangesW = modkernel32.NewProc("ReadDirectoryChangesW")
	procCreateIoCompletionPort = modkernel32.NewProc("CreateIoCompletionPort")
	procReadFile              = modkernel32.NewProc("ReadFile")
)

type fd uintptr

// x/sys and syscall spell a socket call's routine `croutine *byte`.
func recvPtr(s syscall.Handle, bufs *syscall.WSABuf, bufcnt uint32, recvd *uint32, flags *uint32, overlapped *syscall.Overlapped, croutine *byte) error {
	r1, _, e1 := syscall.SyscallN(procWSARecv.Addr(), uintptr(s), uintptr(unsafe.Pointer(bufs)), uintptr(bufcnt), uintptr(unsafe.Pointer(recvd)), uintptr(unsafe.Pointer(flags)), uintptr(unsafe.Pointer(overlapped)), uintptr(unsafe.Pointer(croutine)))
	if r1 != 0 {
		return e1
	}
	return nil
}

// mkwinsyscall spells a uintptr routine completionRoutine.
func readDir(handle syscall.Handle, buf *byte, buflen uint32, ov *syscall.Overlapped, completionRoutine uintptr) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(handle), uintptr(unsafe.Pointer(buf)), uintptr(buflen), 0, 0, 0, uintptr(unsafe.Pointer(ov)), completionRoutine)
	if r1 == 0 {
		return e1
	}
	return nil
}

// A handle whose type is not named Handle.
func associateFd(h fd, port fd) error {
	r0, _, e1 := syscall.SyscallN(procCreateIoCompletionPort.Addr(), uintptr(h), uintptr(port), 0, 0)
	if r0 == 0 {
		return e1
	}
	return nil
}

func readFd(h fd, buf *byte, n uint32, done *uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(buf)), uintptr(n), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

var procCancelIoEx = modkernel32.NewProc("CancelIoEx")

// A raw uintptr handle, as os.File.Fd() returns it.
func readRaw(h uintptr, buf *byte, n uint32, done *uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadFile.Addr(), h, uintptr(unsafe.Pointer(buf)), uintptr(n), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func cancelRaw(h uintptr, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), h, uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func main() {
	fmt.Println(readRaw, cancelRaw)
	fmt.Println(recvPtr, readDir, associateFd, readFd)
}
