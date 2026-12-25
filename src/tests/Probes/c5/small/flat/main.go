package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

func recv(fd int, rsa *syscall.RawSockaddrAny) {
	b := make([]byte, 8)
	l := uint32(syscall.SizeofSockaddrAny)
	syscall.Syscall6(syscall.SYS_RECVFROM, uintptr(fd), uintptr(unsafe.Pointer(&b[0])), 8, 0, uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(&l)))
}

func sock() (int, syscall.Sockaddr) {
	fd, _ := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	syscall.Bind(fd, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}})
	sa, _ := syscall.Getsockname(fd)
	return fd, sa
}

func main() {
	rsas := make([]syscall.RawSockaddrAny, 2)
	a, sa := sock()
	b, sb := sock()
	done := make(chan bool)
	go func() { recv(a, &rsas[0]); done <- true }()
	time.Sleep(300 * time.Millisecond)
	syscall.Sendto(b, []byte("x"), 0, sb)
	recv(b, &rsas[1])
	fmt.Println(rsas[1].Addr.Family)
	syscall.Sendto(b, []byte("x"), 0, sa)
	<-done
	fmt.Println(rsas[0].Addr.Family, rsas[1].Addr.Family)
}
