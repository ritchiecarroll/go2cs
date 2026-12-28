//go:build linux

// UnsafePointerFieldSyscall: a struct with fields of the type unsafe.Pointer is given to the kernel. What such a field names is
// a byte array, an element of a slice, a number beside a string, another struct with such fields, or nothing, and the kernel
// reads and writes it as in Go.
package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

type iovec struct {
	base unsafe.Pointer
	n    uint64
}

type raw unsafe.Pointer

// The same with a defined type.
type iovec2 struct {
	base raw
	n    uint64
}

type msghdr struct {
	name    unsafe.Pointer
	namelen uint32
	iov     unsafe.Pointer
	iovlen  uint64
	control unsafe.Pointer
	conlen  uint64
	flags   int32
}

type ifreq struct {
	name [16]byte
	data [24]byte
}

type ifconf struct {
	size int32
	req  unsafe.Pointer
}

type record struct {
	name string
	word uint32
	c    byte
}

type header struct {
	id   uint16
	body [6]byte
}

func check(name string, trap, a, b, c uintptr) uintptr {
	r, _, e := syscall.Syscall(trap, a, b, c)
	if e != 0 {
		fmt.Println(name, "errno", e)
	}
	return r
}

func vectors(r, w int) {
	var fixed [5]byte
	copy(fixed[:], "fixed")
	list := []byte("0123456789")
	rec := &record{name: "a name", word: 0x64636261, c: '!'}
	out := []iovec{
		{unsafe.Pointer(&fixed), 5},
		{unsafe.Pointer(&list[3]), 4},
		{nil, 0},
		{unsafe.Pointer(&rec.word), 4},
		{unsafe.Pointer(&rec.c), 1},
	}
	fmt.Println("writev", check("writev", syscall.SYS_WRITEV, uintptr(w), uintptr(unsafe.Pointer(&out[0])), uintptr(len(out))))
	buf := make([]byte, 64)
	n, err := syscall.Read(r, buf)
	fmt.Printf("%q %v\n", buf[:n], err)

	syscall.Write(w, []byte("ABCDEFGHIJKLMNOP"))
	in := [3]iovec{{unsafe.Pointer(&rec.word), 4}, {unsafe.Pointer(&list[1]), 2}, {unsafe.Pointer(&fixed), 5}}
	fmt.Println("readv", check("readv", syscall.SYS_READV, uintptr(r), uintptr(unsafe.Pointer(&in)), 3))
	fmt.Printf("%x %q %q %q\n", rec.word, list, fixed, rec.name)
	fmt.Println("kept", in[0].base == unsafe.Pointer(&rec.word), in[2].base == unsafe.Pointer(&fixed))

	// A struct whose fields are arrays, and a defined pointer type.
	h := &header{}
	one := iovec2{raw(unsafe.Pointer(h)), uint64(unsafe.Sizeof(*h))}
	n = int(check("readv", syscall.SYS_READV, uintptr(r), uintptr(unsafe.Pointer(&one)), 1))
	fmt.Printf("readv %d %x %q\n", n, h.id, h.body[:n-2])
}

func messages() {
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_DGRAM, 0)
	if err != nil {
		panic(err)
	}
	defer syscall.Close(pair[0])
	defer syscall.Close(pair[1])

	sent := &header{id: 0x4241, body: [6]byte{'m', 's', 'g', '1', '2', '3'}}
	tail := []byte("tail")
	iov := [2]iovec{{unsafe.Pointer(sent), 8}, {unsafe.Pointer(&tail[0]), 4}}
	m := &msghdr{iov: unsafe.Pointer(&iov[0]), iovlen: 2}
	fmt.Println("sendmsg", check("sendmsg", syscall.SYS_SENDMSG, uintptr(pair[0]), uintptr(unsafe.Pointer(m)), 0))

	got := &header{}
	var rest [16]byte
	var from [110]byte
	back := []iovec{{unsafe.Pointer(got), 8}, {unsafe.Pointer(&rest), 16}}
	m = &msghdr{name: unsafe.Pointer(&from), namelen: 110, iov: unsafe.Pointer(&back[0]), iovlen: 2, flags: -1}
	n := check("recvmsg", syscall.SYS_RECVMSG, uintptr(pair[1]), uintptr(unsafe.Pointer(m)), 0)
	fmt.Printf("recvmsg %d %x %q %q flags %d name %d\n", n, got.id, got.body, rest[:n-8], m.flags, m.namelen)
	fmt.Println("kept", (*[110]byte)(m.name) == &from, m.control == nil)
}

func interfaces() {
	s, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		panic(err)
	}
	defer syscall.Close(s)
	list := make([]ifreq, 32)
	c := ifconf{size: int32(uintptr(len(list)) * unsafe.Sizeof(list[0])), req: unsafe.Pointer(&list[0])}
	check("ifconf", syscall.SYS_IOCTL, uintptr(s), syscall.SIOCGIFCONF, uintptr(unsafe.Pointer(&c)))
	count := int(c.size) / int(unsafe.Sizeof(list[0]))
	fmt.Println("interfaces", count)
	for _, r := range list[:count] {
		n := 0
		for r.name[n] != 0 {
			n++
		}
		fmt.Println(string(r.name[:n]), r.data[4:8])
	}
}

func main() {
	var p [2]int
	if err := syscall.Pipe(p[:]); err != nil {
		panic(err)
	}
	vectors(p[0], p[1])
	syscall.Close(p[0])
	syscall.Close(p[1])
	messages()
	interfaces()

	// A bad address is still the kernel's to refuse.
	bad := iovec{unsafe.Pointer(uintptr(8)), 4}
	_, _, e := syscall.Syscall(syscall.SYS_WRITEV, os.Stdout.Fd(), uintptr(unsafe.Pointer(&bad)), 1)
	fmt.Println("fault", e)
}
