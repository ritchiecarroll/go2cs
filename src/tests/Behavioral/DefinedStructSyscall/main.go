//go:build linux

// DefinedStructSyscall: a struct of a type defined over another struct (`type termios syscall.Termios`) is given to the kernel
// and read as bytes. It has the fields of the struct it is defined over, at the same places, so every call answers as it does
// for that struct: one that holds arrays, one that holds pointers, one in another struct, in a slice, and in mapped memory.
package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

type termios syscall.Termios
type utsname syscall.Utsname
type again utsname
type sysinfo syscall.Sysinfo_t
type stat syscall.Stat_t
type timeval syscall.Timeval
type iovec syscall.Iovec
type iovec2 iovec
type msghdr syscall.Msghdr
type epollEvent syscall.EpollEvent
type inet4 syscall.RawSockaddrInet4
type anyAddr syscall.RawSockaddrAny

// A struct of this package, and a type defined over it.
type machine struct {
	Tag  [4]byte
	Now  timeval
	Name utsname
}
type host machine

// The fields of syscall.Termios on linux/amd64 and linux/arm64, written out.
type written struct {
	Iflag, Oflag, Cflag, Lflag uint32
	Line                       uint8
	Cc                         [32]uint8
	Ispeed, Ospeed             uint32
}
type own written

func text[T int8 | uint8](b []T) string {
	s := ""
	for _, c := range b {
		if c == 0 {
			break
		}
		s += string(rune(c))
	}
	return s
}

func section(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "panic:", e)
		}
	}()
	fmt.Println("--", name)
	f()
}

func call(trap, a, b, c uintptr) (uintptr, syscall.Errno) {
	n, _, e := syscall.Syscall(trap, a, b, c)
	return n, e
}

func names() {
	u := new(utsname)
	_, _, e := syscall.Syscall(syscall.SYS_UNAME, uintptr(unsafe.Pointer(u)), 0, 0)
	fmt.Println("new", e, text(u.Sysname[:]))

	var v utsname
	_, _, e = syscall.RawSyscall(syscall.SYS_UNAME, uintptr(unsafe.Pointer(&v)), 0, 0)
	fmt.Println("raw", e, text(v.Sysname[:]), v == *u)

	var a again
	_, _, e = syscall.Syscall(syscall.SYS_UNAME, uintptr(unsafe.Pointer(&a)), 0, 0)
	fmt.Println("defined twice", e, text(a.Sysname[:]))

	list := make([]utsname, 2)
	_, _, e = syscall.Syscall(syscall.SYS_UNAME, uintptr(unsafe.Pointer(&list[1])), 0, 0)
	fmt.Println("element", e, text(list[1].Sysname[:]), list[0].Sysname[0])

	var p syscall.Utsname
	_, _, e = syscall.Syscall(syscall.SYS_UNAME, uintptr(unsafe.Pointer(&p)), 0, 0)
	fmt.Println("the struct itself", e, p == syscall.Utsname(v))

	h := host{Tag: [4]byte{1, 2, 3, 4}}
	_, _, e = syscall.Syscall(syscall.SYS_UNAME, uintptr(unsafe.Pointer(&h.Name)), 0, 0)
	_, _, e2 := syscall.Syscall(syscall.SYS_GETTIMEOFDAY, uintptr(unsafe.Pointer(&h.Now)), 0, 0)
	fmt.Println("field", e, e2, text(h.Name.Sysname[:]), h.Now.Sec > 1000, h.Tag)
}

func answers() {
	var s sysinfo
	_, _, e := syscall.Syscall(syscall.SYS_SYSINFO, uintptr(unsafe.Pointer(&s)), 0, 0)
	fmt.Println("sysinfo", e, s.Totalram > 0, s.Unit > 0)

	f, err := os.Open("/")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	var st stat
	_, _, e = syscall.Syscall(syscall.SYS_FSTAT, f.Fd(), uintptr(unsafe.Pointer(&st)), 0)
	fmt.Println("fstat", e, st.Mode&syscall.S_IFMT == syscall.S_IFDIR, st.Nlink > 0)
}

func terminal() {
	f, err := os.Open("/dev/ptmx")
	if err != nil {
		fmt.Println("no pseudo terminal")
		return
	}
	defer f.Close()
	var t termios
	_, e := call(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&t)))
	fmt.Println("get", e, t.Cflag, t.Cc)
	t.Cc[3] = 9
	t.Lflag &^= syscall.ECHO
	_, e = call(syscall.SYS_IOCTL, f.Fd(), syscall.TCSETS, uintptr(unsafe.Pointer(&t)))
	var plain syscall.Termios
	_, e2 := call(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&plain)))
	fmt.Println("set", e, e2, plain.Cc, plain.Lflag == t.Lflag)
	var o own
	_, e = call(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&o)))
	fmt.Println("written out", e, o.Cc == plain.Cc, o.Lflag == t.Lflag)
}

func vectors() {
	var p [2]int
	if err := syscall.Pipe(p[:]); err != nil {
		fmt.Println(err)
		return
	}
	r, w := uintptr(p[0]), uintptr(p[1])
	out := []byte("onetwothree")
	v := []iovec2{{Base: &out[0], Len: 3}, {Base: &out[6], Len: 5}}
	n, e := call(syscall.SYS_WRITEV, w, uintptr(unsafe.Pointer(&v[0])), 2)
	fmt.Println("writev", n, e)
	syscall.SetNonblock(p[0], true)
	in := make([]byte, 10)
	one := iovec{Base: &in[1], Len: 9}
	n, e = call(syscall.SYS_READV, r, uintptr(unsafe.Pointer(&one)), 1)
	fmt.Println("readv", n, e, text(in[1:]), one.Base == &in[1])

	syscall.Write(p[1], []byte("release"))
	var u utsname
	n, e = call(syscall.SYS_READ, r, uintptr(unsafe.Pointer(&u.Release[0])), 65)
	fmt.Println("into an array of it", n, e, text(u.Release[:]))

	h := host{Tag: [4]byte{'t', 'a', 'g', '!'}}
	h.Now.Sec = 7
	h.Name.Sysname[1] = 5
	n, e = call(syscall.SYS_WRITE, w, uintptr(unsafe.Pointer(&h)), 26)
	got := make([]byte, 30)
	m, err := syscall.Read(p[0], got)
	fmt.Println("written as bytes", n, e, m, err, got)

	ep, err := syscall.EpollCreate1(0)
	fmt.Println(err)
	ev := epollEvent{Events: syscall.EPOLLIN, Fd: 77}
	_, _, e = syscall.Syscall6(syscall.SYS_EPOLL_CTL, uintptr(ep), syscall.EPOLL_CTL_ADD, r, uintptr(unsafe.Pointer(&ev)), 0, 0)
	syscall.Write(p[1], []byte("x"))
	evs := make([]epollEvent, 3)
	n, _, e2 := syscall.Syscall6(syscall.SYS_EPOLL_PWAIT, uintptr(ep), uintptr(unsafe.Pointer(&evs[0])), 3, 0, 0, 0)
	fmt.Println("epoll", e, n, e2, evs[0].Events, evs[0].Fd)
}

func messages() {
	sp, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_DGRAM, 0)
	if err != nil {
		fmt.Println(err)
		return
	}
	out := []byte("message")
	ov := iovec{Base: &out[0], Len: 7}
	oh := msghdr{Iov: (*syscall.Iovec)(&ov), Iovlen: 1}
	n, e := call(syscall.SYS_SENDMSG, uintptr(sp[0]), uintptr(unsafe.Pointer(&oh)), 0)
	fmt.Println("sendmsg", n, e)
	in := make([]byte, 4)
	iv := syscall.Iovec{Base: &in[0], Len: 4}
	ih := msghdr{Iov: &iv, Iovlen: 1}
	n, e = call(syscall.SYS_RECVMSG, uintptr(sp[1]), uintptr(unsafe.Pointer(&ih)), 0)
	fmt.Println("recvmsg", n, e, string(in), ih.Flags == syscall.MSG_TRUNC, ih.Iov == &iv)

	s, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	fmt.Println(err)
	sa := inet4{Family: syscall.AF_INET, Addr: [4]byte{127, 0, 0, 1}}
	_, e = call(syscall.SYS_BIND, uintptr(s), uintptr(unsafe.Pointer(&sa)), syscall.SizeofSockaddrInet4)
	var got inet4
	l := uint32(syscall.SizeofSockaddrInet4)
	_, e2 := call(syscall.SYS_GETSOCKNAME, uintptr(s), uintptr(unsafe.Pointer(&got)), uintptr(unsafe.Pointer(&l)))
	fmt.Println("bind", e, e2, got.Family, got.Port != 0, got.Addr, l)
	var a anyAddr
	l = uint32(unsafe.Sizeof(a))
	_, e = call(syscall.SYS_GETSOCKNAME, uintptr(s), uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&l)))
	fmt.Println("getsockname", e, a.Addr.Family, a.Addr.Data[2], l)
}

func bytes() {
	var t termios
	t.Cc[3] = 5
	t.Iflag = 0x01020304
	b := make([]byte, 60)
	n := copy(b, (*[60]byte)(unsafe.Pointer(&t))[:])
	fmt.Println("out", n, b[:4], b[20])
	b[21] = 9
	copy((*[60]byte)(unsafe.Pointer(&t))[:], b)
	fmt.Println("in", t.Cc[3], t.Cc[4])

	var o own
	o.Cc[3] = 6
	copy(b, (*[60]byte)(unsafe.Pointer(&o))[:])
	b[21] = 7
	copy((*[60]byte)(unsafe.Pointer(&o))[:], b)
	fmt.Println("written out", b[20], o.Cc[3], o.Cc[4])

	c := make([]byte, 64)
	p := (*termios)(unsafe.Pointer(&c[0]))
	p.Cc[3] = 8
	p.Ospeed = 0x0a0b0c0d
	fmt.Println("over a slice", c[20:22], c[56:60], p.Cc[:5])
}

func mapped() {
	mem, err := syscall.Mmap(-1, 0, 4096, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer syscall.Munmap(mem)
	copy(mem[65:], "node")
	u := (*utsname)(unsafe.Pointer(&mem[0]))
	fmt.Println("read", text(u.Nodename[:]), u.Nodename[1])
	u.Release[0] = 'r'
	fmt.Println("field", mem[130])
	_, _, e := syscall.Syscall(syscall.SYS_UNAME, uintptr(unsafe.Pointer(u)), 0, 0)
	fmt.Println("call", e, text(mem[:10]), text(u.Sysname[:]))
}

func main() {
	section("names", names)
	section("answers", answers)
	section("terminal", terminal)
	section("vectors", vectors)
	section("messages", messages)
	section("bytes", bytes)
	section("mapped", mapped)
}
