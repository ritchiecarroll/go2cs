package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	fmt.Println("load")
	h, err := syscall.LoadLibrary("kernel32.dll")
	fmt.Println("loaded", h != 0, err)
	name := "GetVersion"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println("get", name)
	proc, err := syscall.GetProcAddress(h, name)
	fmt.Println("got", proc != 0, err)
	fmt.Println("call")
	r, _, _ := syscall.SyscallN(proc, 0, 0, 0)
	fmt.Println("called", r != 0)
	fmt.Println("free", syscall.FreeLibrary(h))
}
