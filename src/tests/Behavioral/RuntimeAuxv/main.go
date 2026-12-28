package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	_ "unsafe" // for linkname
)

// The pull golang.org/x/sys/cpu and golang.org/x/sys/unix have.
//
//go:linkname runtimeGetAuxv runtime.getAuxv
func runtimeGetAuxv() []uintptr

const (
	atPagesz = 6
	atUID    = 11
	atHwcap  = 16
	atSecure = 23
)

func find(auxv []uintptr, tag uintptr) (uintptr, bool) {
	for i := 0; i+1 < len(auxv); i += 2 {
		if auxv[i] == tag {
			return auxv[i+1], true
		}
	}

	return 0, false
}

func main() {
	auxv := runtimeGetAuxv()

	if runtime.GOOS != "linux" {
		fmt.Println("pairs:", len(auxv)/2, "of", len(auxv))
		return
	}

	size, ok := find(auxv, atPagesz)
	fmt.Println("page size:", ok, int(size) == os.Getpagesize())

	uid, ok := find(auxv, atUID)
	fmt.Println("user:", ok, int(uid) == os.Getuid())

	secure, ok := find(auxv, atSecure)
	fmt.Println("secure:", ok, secure)

	hwcap, ok := find(auxv, atHwcap)
	fmt.Println("hardware bits:", ok, hwcap != 0)

	_, ok = find(auxv, 0)
	fmt.Println("even:", len(auxv)%2 == 0, "end mark inside:", ok, "room behind:", cap(auxv)-len(auxv))

	// The kernel's own copy has the same pairs in the same order.
	raw, err := os.ReadFile("/proc/self/auxv")
	same := err == nil && len(raw) >= len(auxv)*8

	for i := 0; same && i < len(auxv); i++ {
		same = uintptr(binary.NativeEndian.Uint64(raw[i*8:])) == auxv[i]
	}

	fmt.Println("same as the kernel's:", same)
}
