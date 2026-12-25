package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modkernel32 = syscall.NewLazyDLL("kernel32.dll")

	procReadFile                  = modkernel32.NewProc("ReadFile")
	procCloseHandle               = modkernel32.NewProc("CloseHandle")
	procCancelIoEx                = modkernel32.NewProc("CancelIoEx")
	procGetQueuedCompletionStatus = modkernel32.NewProc("GetQueuedCompletionStatus")
)

var calls int

func nextFd() uintptr {
	calls++
	return uintptr(calls)
}

func nextHandle() syscall.Handle {
	calls++
	return syscall.Handle(calls)
}

// The handle is a call with a side effect, raw uintptr.
func readCall(buf *byte, n uint32, done *uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadFile.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), uintptr(n), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

// The handle is a call with a side effect, typed Handle (the base's handleTyped shape).
func readCallH(buf *byte, n uint32, done *uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadFile.Addr(), uintptr(nextHandle()), uintptr(unsafe.Pointer(buf)), uintptr(n), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func closeCall() error {
	r1, _, e1 := syscall.SyscallN(procCloseHandle.Addr(), nextFd())
	if r1 == 0 {
		return e1
	}
	return nil
}

func cancelCall(ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), nextFd(), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

// A buffer whose name holds "routine".
func readRoutineBuf(h syscall.Handle, routineBuf *byte, n uint32, done *uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadFile.Addr(), uintptr(h), uintptr(unsafe.Pointer(routineBuf)), uintptr(n), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

// The counted form.
func read6(h uintptr, buf *byte, n uint32, done *uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.Syscall6(procReadFile.Addr(), 5, h, uintptr(unsafe.Pointer(buf)), uintptr(n), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

// A dequeue names a port; no handle is needed.
func dequeue(port syscall.Handle, qty *uint32, key *uintptr, ov **syscall.Overlapped, ms uint32) error {
	r1, _, e1 := syscall.SyscallN(procGetQueuedCompletionStatus.Addr(), uintptr(port), uintptr(unsafe.Pointer(qty)), uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(ov)), uintptr(ms))
	if r1 == 0 {
		return e1
	}
	return nil
}

func main() {
	fmt.Println(readCall, readCallH, closeCall, cancelCall, readRoutineBuf, read6, dequeue)
}
