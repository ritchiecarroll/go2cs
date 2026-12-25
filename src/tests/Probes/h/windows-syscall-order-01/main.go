package main

import (
	"fmt"
	"syscall"
)

var (
	modkernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procWriteFile                  = modkernel32.NewProc("WriteFile")
	procReadFile                   = modkernel32.NewProc("ReadFile")
	procPostQueuedCompletionStatus = modkernel32.NewProc("PostQueuedCompletionStatus")
)

var calls int

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

func main() {
	fmt.Println(calls)
}
