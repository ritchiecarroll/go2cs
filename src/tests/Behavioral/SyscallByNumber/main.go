//go:build linux || darwin

// A system call by its number (issue 180): on macOS a converted program of go2cs 1.26.12.2 or earlier ends at the first one.
package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func main() {
	pid, _, errno := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
	fmt.Println(int(pid) == os.Getpid(), errno)
	pid, _, errno = syscall.RawSyscall(syscall.SYS_GETPID, 0, 0, 0)
	fmt.Println(int(pid) == os.Getpid(), errno)
	var ws [4]uint16
	_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, 999, syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&ws)))
	fmt.Println(errno)
	b := []byte("written\n")
	n, _, errno := syscall.Syscall6(syscall.SYS_WRITE, 1, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, 0, 0)
	fmt.Println(n, errno)
}
