//go:build linux

// copy, append and clear of 3 GB of mapped memory in one call, whose bytes .NET counts in more than one span (issue 99).
// The 5 GB are one file of 16 MB, mapped 320 times side by side, so that writing them all takes 16 MB of memory: what a
// call wrote at its far end is read back at the start.
package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

type mapping []byte

func main() {
	const part, size = 16 << 20, 5 << 30
	f, _ := os.CreateTemp("", "mapped")
	defer os.Remove(f.Name())
	f.Truncate(part)
	base, _, e := syscall.Syscall6(syscall.SYS_MMAP, 0xa0<<32, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS|syscall.MAP_NORESERVE, ^uintptr(0), 0)
	if e != 0 {
		fmt.Println(e)
		return
	}
	for off := uintptr(0); off < size; off += part {
		if _, _, e := syscall.Syscall6(syscall.SYS_MMAP, base+off, part, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED|syscall.MAP_FIXED, f.Fd(), 0); e != 0 {
			fmt.Println(e)
			return
		}
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(base)), size)
	set := func(v byte) {
		for i := 0; i < part; i++ {
			b[i] = v
		}
	}
	set(3)
	fmt.Println(len(b), b[size-1])
	fmt.Println("copy", copy(b[part:], b[:3<<30]), b[7])
	fmt.Println("copy named", copy(mapping(b)[part:], mapping(b)[:3<<30]), b[7])
	t := append(b[:1<<30], b[1<<31:]...)
	fmt.Println("append", len(t), cap(t), t[len(t)-1])
	clear(b[1<<30:])
	fmt.Println("clear", b[0], b[part-1])
	set(4)
	clear(mapping(b)[1<<30:])
	fmt.Println("clear named", b[0], b[part-1])
	set(5)
	t = append(b[:1<<20], make([]byte, 3<<30)...)
	fmt.Println("append zeros", len(t), b[0], b[1<<20-1], b[part-1])
	fmt.Println("done")
}
