package main

import "syscall"

var c3h uintptr
var c3pc = first(syscall.SyscallN(procCloseHandle.Addr(), c3h))

func c3after() int {
	calls++
	return calls
}
