package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modkernel32 = syscall.NewLazyDLL("kernel32.dll")

	procReadDirectoryChangesW              = modkernel32.NewProc("ReadDirectoryChangesW")
	procGetQueuedCompletionStatus          = modkernel32.NewProc("GetQueuedCompletionStatus")
	procPostQueuedCompletionStatus         = modkernel32.NewProc("PostQueuedCompletionStatus")
	procGetOverlappedResult                = modkernel32.NewProc("GetOverlappedResult")
	procCancelIoEx                         = modkernel32.NewProc("CancelIoEx")
	procCreateIoCompletionPort             = modkernel32.NewProc("CreateIoCompletionPort")
	procSetFileCompletionNotificationModes = modkernel32.NewProc("SetFileCompletionNotificationModes")
	procCloseHandle                        = modkernel32.NewProc("CloseHandle")
	procGetFileSize                        = modkernel32.NewProc("GetFileSize")

	modws2_32   = syscall.NewLazyDLL("ws2_32.dll")
	procWSASend = modws2_32.NewProc("WSASend")
)

// A handle type with another name, as a third-party package may declare one.
type fileHandle uintptr

type watch struct {
	ov   syscall.Overlapped
	path string
}

// SUBMIT - an *Overlapped argument; the buffer before it is retained.
func submit(handle syscall.Handle, buf *byte, buflen uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(handle), uintptr(unsafe.Pointer(buf)), uintptr(buflen), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

// DEQUEUE - a **T whose first field is an Overlapped.
func dequeue(port syscall.Handle, qty *uint32, key *uintptr, w **watch) error {
	r1, _, e1 := syscall.SyscallN(procGetQueuedCompletionStatus.Addr(), uintptr(port), uintptr(unsafe.Pointer(qty)), uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(w)), 0xFFFFFFFF)
	if r1 == 0 {
		return e1
	}
	return nil
}

// POST - PostQueuedCompletionStatus hands the kernel a token.
func post(port syscall.Handle, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procPostQueuedCompletionStatus.Addr(), uintptr(port), 0, 0, uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

// HARVEST - GetOverlappedResult looks the record up and may release it.
func harvest(handle syscall.Handle, ov *syscall.Overlapped, done *uint32) error {
	r1, _, e1 := syscall.SyscallN(procGetOverlappedResult.Addr(), uintptr(handle), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(done)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

// LOOKUP - CancelIoEx looks the record up and releases nothing.
func cancel(handle syscall.Handle, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), uintptr(handle), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

// OBSERVERS - the handle's port, its completion modes in both funnel forms, and its close.
func associate(handle syscall.Handle, port syscall.Handle) error {
	r0, _, e1 := syscall.SyscallN(procCreateIoCompletionPort.Addr(), uintptr(handle), uintptr(port), 0, 0)
	if r0 == 0 {
		return e1
	}
	return nil
}

func modesN(handle syscall.Handle, flags uint8) error {
	r1, _, e1 := syscall.SyscallN(procSetFileCompletionNotificationModes.Addr(), uintptr(handle), uintptr(flags))
	if r1 == 0 {
		return e1
	}
	return nil
}

func modesCounted(handle syscall.Handle, flags uint8) error {
	r1, _, e1 := syscall.Syscall(procSetFileCompletionNotificationModes.Addr(), 2, uintptr(handle), uintptr(flags), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

func closeIt(handle syscall.Handle) error {
	r1, _, e1 := syscall.SyscallN(procCloseHandle.Addr(), uintptr(handle))
	if r1 == 0 {
		return e1
	}
	return nil
}

// HANDLE BY POSITION - a raw uintptr (os.File.Fd()) and a handle type named otherwise.
func submitFd(fd uintptr, buf *byte, buflen uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), fd, uintptr(unsafe.Pointer(buf)), uintptr(buflen), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

func cancelFd(fd uintptr, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), fd, uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func associateNamed(h fileHandle, port syscall.Handle) error {
	r0, _, e1 := syscall.SyscallN(procCreateIoCompletionPort.Addr(), uintptr(h), uintptr(port), 0, 0)
	if r0 == 0 {
		return e1
	}
	return nil
}

// ROUTINE - x/sys's socket wrappers take the completion routine as croutine *byte, a pointer.
func wsaSend(s syscall.Handle, bufs *syscall.WSABuf, bufcnt uint32, sent *uint32, flags uint32, ov *syscall.Overlapped, croutine *byte) error {
	r1, _, e1 := syscall.Syscall9(procWSASend.Addr(), 7, uintptr(s), uintptr(unsafe.Pointer(bufs)), uintptr(bufcnt), uintptr(unsafe.Pointer(sent)), uintptr(flags), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(croutine)), 0, 0)
	if r1 != 0 {
		return e1
	}
	return nil
}

// ONE EVALUATION - a handle that is a call is evaluated once, for the system call and the door alike.
var fds uintptr

func nextFd() uintptr {
	fds++
	return fds
}

func submitNext(buf *byte, buflen uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), nextFd(), uintptr(unsafe.Pointer(buf)), uintptr(buflen), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

func cancelNext(ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procCancelIoEx.Addr(), nextFd(), uintptr(unsafe.Pointer(ov)))
	if r1 == 0 {
		return e1
	}
	return nil
}

func closeNext() error {
	r1, _, e1 := syscall.SyscallN(procCloseHandle.Addr(), nextFd())
	if r1 == 0 {
		return e1
	}
	return nil
}

// NOT A ROUTINE - a buffer whose name contains "routine", before the OVERLAPPED.
func submitRoutineBuf(h syscall.Handle, routineBuf *byte, n uint32, ov *syscall.Overlapped) error {
	r1, _, e1 := syscall.SyscallN(procReadDirectoryChangesW.Addr(), uintptr(h), uintptr(unsafe.Pointer(routineBuf)), uintptr(n), 0, 0, 0, uintptr(unsafe.Pointer(ov)), 0)
	if r1 == 0 {
		return e1
	}
	return nil
}

// SPREAD - an argument list the door cannot see into is left alone.
func closeSpread(args ...uintptr) error {
	r1, _, e1 := syscall.SyscallN(procCloseHandle.Addr(), args...)
	if r1 == 0 {
		return e1
	}
	return nil
}

// CONTROL - a pointer argument that is not an OVERLAPPED, on a proc the door does not know.
func control(handle syscall.Handle, high *uint32) uint32 {
	r0, _, _ := syscall.SyscallN(procGetFileSize.Addr(), uintptr(handle), uintptr(unsafe.Pointer(high)))
	return uint32(r0)
}

func main() {
	var w *watch
	fmt.Println(submit, dequeue, post, harvest, cancel, associate, modesN, modesCounted, closeIt, control, w)
	fmt.Println(submitFd, cancelFd, associateNamed, wsaSend)
	fmt.Println(submitNext, cancelNext, closeNext, submitRoutineBuf, closeSpread)
}
