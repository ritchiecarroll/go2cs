package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type opts struct {
	pad  int
	size uint32
	ling syscall.Linger
}

func init() {
	fd, _ := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	defer syscall.Close(fd)
	o := &opts{pad: 3}
	o.ling = syscall.Linger{Onoff: 1, Linger: 9}
	fmt.Println(syscall_setsockopt(fd, syscall.SOL_SOCKET, syscall.SO_LINGER, unsafe.Pointer(&o.ling), unsafe.Sizeof(o.ling)))
	var got opts
	got.size = uint32(unsafe.Sizeof(got.ling))
	fmt.Println(syscall_getsockopt(fd, syscall.SOL_SOCKET, syscall.SO_LINGER, unsafe.Pointer(&got.ling), &got.size), got)
	var one byte = 0xee
	short := uint32(1)
	fmt.Println(syscall_getsockopt(fd, syscall.SOL_SOCKET, syscall.SO_LINGER, unsafe.Pointer(&one), &short), one, short)
	get, set := syscall_getsockopt, syscall_setsockopt
	v, n := int32(1), uint32(4)
	fmt.Println(set(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, unsafe.Pointer(&v), 4))
	v = 0
	fmt.Println(get(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, unsafe.Pointer(&v), &n), v, n)
	bad := uint32(77)
	err := get(-1, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, unsafe.Pointer(&v), &bad)
	fmt.Println(err, err == syscall.EBADF, bad)
	fmt.Println(get(fd, 9999, 1, unsafe.Pointer(&v), &n), n)
	fmt.Println(syscall_getsockopt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, unsafe.Pointer(&v), nil))
	u, _ := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	b := []byte{224, 0, 0, 5, 127, 0, 0, 1}
	fmt.Println(syscall_setsockopt(u, syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, unsafe.Pointer(&b[0]), 8))
	fmt.Println(syscall_setsockopt(u, syscall.IPPROTO_IP, syscall.IP_ADD_MEMBERSHIP, unsafe.Pointer(&b[0]), 8))
	syscall.Close(u)
}
