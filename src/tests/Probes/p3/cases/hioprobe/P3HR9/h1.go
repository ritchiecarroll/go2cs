package main

import "syscall"

var procCloseHandle *syscall.LazyProc

func first(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

var h1x = first(syscall.SyscallN(procCloseHandle.Addr(), 7))

func h1after() int {
	return 1
}
