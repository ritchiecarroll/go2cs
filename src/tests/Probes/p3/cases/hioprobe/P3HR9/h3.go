package main

import "syscall"

var procSetFileCompletionNotificationModes *syscall.LazyProc

func first3(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

var h3flag bool
var h3x = h3flag || first3(syscall.SyscallN(procSetFileCompletionNotificationModes.Addr(), 7, 1)) != 0

func h3after() int {
	return 1
}
