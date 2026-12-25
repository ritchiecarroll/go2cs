package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var b [65]byte

func first(a, _ uintptr, _ syscall.Errno) uintptr { return a }

var n = first(syscall.Syscall(syscall.SYS_GETCWD, uintptr(unsafe.Pointer(&b)), 65, 0))

func main() { fmt.Println(n > 0) }
