//go:build linux || darwin

// Guards the two socket option pulls golang.org/x/net makes through //go:linkname (internal/socket/sys_unix.go):
// syscall.getsockopt and syscall.setsockopt, under every option its ipv4 and ipv6 packages read or set. Both have Go
// bodies in syscall; the pull declares the length as a *uint32 where syscall has a *_Socklen. The pulls must reach the
// kernel, not a throwing stub: a value set is the value read back, the length comes back through the caller's pointer,
// and a bad descriptor answers EBADF.
package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

//go:linkname syscall_getsockopt syscall.getsockopt
func syscall_getsockopt(s, level, name int, val unsafe.Pointer, vallen *uint32) error

//go:linkname syscall_setsockopt syscall.setsockopt
func syscall_setsockopt(s, level, name int, val unsafe.Pointer, vallen uintptr) error

func getsockopt(s uintptr, level, name int, b []byte) (int, error) {
	l := uint32(len(b))
	err := syscall_getsockopt(int(s), level, name, unsafe.Pointer(&b[0]), &l)
	return int(l), err
}

func setsockopt(s uintptr, level, name int, b []byte) error {
	return syscall_setsockopt(int(s), level, name, unsafe.Pointer(&b[0]), uintptr(len(b)))
}

func main() {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		fmt.Println("socket:", err)
		return
	}
	defer syscall.Close(fd)

	for _, ttl := range []byte{1, 77, 255} {
		if err := setsockopt(uintptr(fd), syscall.IPPROTO_IP, syscall.IP_TTL, []byte{ttl, 0, 0, 0}); err != nil {
			fmt.Println("set:", err)
			return
		}

		b := make([]byte, 4)
		n, err := getsockopt(uintptr(fd), syscall.IPPROTO_IP, syscall.IP_TTL, b)
		fmt.Println("ttl", ttl, "read back", n, b, err)
	}

	// The buffer is longer than the option: the length that comes back is the option's.
	b := make([]byte, 16)
	n, err := getsockopt(uintptr(fd), syscall.SOL_SOCKET, syscall.SO_TYPE, b)
	fmt.Println("type", n, b[0] == syscall.SOCK_DGRAM, err)

	n, err = getsockopt(^uintptr(0), syscall.SOL_SOCKET, syscall.SO_TYPE, b)
	fmt.Println("bad descriptor:", n, err, err == syscall.EBADF)
	fmt.Println("bad descriptor:", setsockopt(^uintptr(0), syscall.IPPROTO_IP, syscall.IP_TTL, b[:4]))
}
