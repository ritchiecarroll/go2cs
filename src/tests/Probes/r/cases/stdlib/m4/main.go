//go:build linux

package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

func recvfrom(fd int, b []byte, rsa *syscall.RawSockaddrAny, n *uint32) int {
	r, _, _ := syscall.Syscall6(syscall.SYS_RECVFROM, uintptr(fd), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(n)))
	return int(r)
}

func bound() (int, *syscall.SockaddrInet4) {
	fd, _ := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	syscall.Bind(fd, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}})
	sa, _ := syscall.Getsockname(fd)
	return fd, sa.(*syscall.SockaddrInet4)
}

// The address is the connection's first field.
type peer struct {
	rsa    syscall.RawSockaddrAny
	closed bool
	count  int
}

func main() {
	fd, addr := bound()
	out, _ := bound()
	p := &peer{}
	b := make([]byte, 8)
	n := uint32(syscall.SizeofSockaddrAny)
	done := make(chan int)
	go func() { done <- recvfrom(fd, b, &p.rsa, &n) }()
	time.Sleep(300 * time.Millisecond)
	p.closed, p.count = true, 7
	syscall.Sendto(out, []byte("hi"), 0, addr)
	fmt.Println("first field", <-done, p.rsa.Addr.Family, n, p.closed, p.count)

	// One slot of a shared slice for each worker.
	fd2, addr2 := bound()
	rsas := make([]syscall.RawSockaddrAny, 2)
	x, y := make([]byte, 8), make([]byte, 8)
	nx, ny := uint32(syscall.SizeofSockaddrAny), uint32(syscall.SizeofSockaddrAny)
	first, second := make(chan int), make(chan int)
	go func() { first <- recvfrom(fd, x, &rsas[0], &nx) }()
	time.Sleep(200 * time.Millisecond)
	go func() { second <- recvfrom(fd2, y, &rsas[1], &ny) }()
	time.Sleep(200 * time.Millisecond)
	syscall.Sendto(out, []byte("two"), 0, addr2)
	fmt.Print("shared slice ", <-second, " ", rsas[1].Addr.Family)
	syscall.Sendto(out, []byte("one"), 0, addr)
	fmt.Println(" then", <-first, rsas[0].Addr.Family, rsas[1].Addr.Family)
}
