package main

import (
	"fmt"
	"syscall"
)

var (
	modkernel32 = syscall.NewLazyDLL("kernel32.dll")

	procReadFile                           = modkernel32.NewProc("ReadFile")
	procCloseHandle                        = modkernel32.NewProc("CloseHandle")
	procCancelIoEx                         = modkernel32.NewProc("CancelIoEx")
	procPostQueuedCompletionStatus         = modkernel32.NewProc("PostQueuedCompletionStatus")
	procCreateIoCompletionPort             = modkernel32.NewProc("CreateIoCompletionPort")
	procSetFileCompletionNotificationModes = modkernel32.NewProc("SetFileCompletionNotificationModes")
	procGetQueuedCompletionStatus          = modkernel32.NewProc("GetQueuedCompletionStatus")
	procGetOverlappedResult                = modkernel32.NewProc("GetOverlappedResult")
)

var calls int
var gh uintptr
var gflag bool

func use(uintptr) {}

func mkh() uintptr { calls++; return gh }

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

func first3(r1, r2 uintptr, e syscall.Errno) (uintptr, uintptr, syscall.Errno) { return r1, r2, e }

func main() {
	fmt.Println(calls)
}
