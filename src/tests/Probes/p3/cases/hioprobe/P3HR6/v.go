package main

import "syscall"

var gh2 uintptr
var pr2, _, _ = syscall.SyscallN(procCloseHandle.Addr(), gh2)
