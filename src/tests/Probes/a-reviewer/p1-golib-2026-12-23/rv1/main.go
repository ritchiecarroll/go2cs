// runtime.Version, and the same long array pointer over a mapped view of ordinary length after %p of its base.
package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	k32          = syscall.NewLazyDLL("kernel32.dll")
	virtualAlloc = k32.NewProc("VirtualAlloc")
)

func show(id string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s panic %v\n", id, r)
		}
	}()
	fmt.Printf("%s %s\n", id, f())
}

func main() {
	v := runtime.Version()
	fmt.Println("01", v, len(v) > 2 && v[:2] == "go")
	show("02 a [1<<20]byte pointer after %p of the base", func() string {
		base, _, _ := virtualAlloc.Call(0x670000010000, 1<<16, 0x3000, 4)
		s := fmt.Sprintf("%p", unsafe.Pointer(base))
		d := (*[1 << 20]byte)(unsafe.Pointer(base))
		p := &d[0x40]
		*p = 21
		return fmt.Sprint(s, " ", d[0x40], *(*byte)(unsafe.Pointer(base + 0x40)))
	})
	show("03 the same with no %p before", func() string {
		base, _, _ := virtualAlloc.Call(0x680000010000, 1<<16, 0x3000, 4)
		d := (*[1 << 20]byte)(unsafe.Pointer(base))
		p := &d[0x40]
		*p = 22
		return fmt.Sprint(d[0x40], *(*byte)(unsafe.Pointer(base + 0x40)))
	})
}
