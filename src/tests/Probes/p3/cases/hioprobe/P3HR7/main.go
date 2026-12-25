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
)

var calls int
var gh uintptr

type holder struct{ h uintptr }

func use(uintptr) {}

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

func main() {
	fmt.Println(calls)
}
