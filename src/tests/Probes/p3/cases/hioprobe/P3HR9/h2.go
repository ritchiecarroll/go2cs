package main

import "syscall"

var procCreateIoCompletionPort *syscall.LazyProc

func first2(r1, r2 uintptr, e syscall.Errno) uintptr { return r1 }

var h2s = []uintptr{first2(syscall.SyscallN(procCreateIoCompletionPort.Addr(), 7, 0, 0, 0))}

func h2after() int {
	return 1
}
