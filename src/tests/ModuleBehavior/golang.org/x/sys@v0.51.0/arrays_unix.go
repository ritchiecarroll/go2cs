//go:build unix

package main

import (
	"fmt"
	"os"
	"reflect"
	"unsafe"

	"golang.org/x/sys/unix"
)

func sum(b []byte) (n int) {
	for _, c := range b {
		n += int(c)
	}
	return
}

func set(p *byte, v byte)  { *p = v }
func first(a [4]byte) byte { a[0]++; return a[0] }
func fill(a *[4]byte)      { a[3] = 44 }
func build() (r unix.RawSockaddrInet4) {
	r.Addr = [4]byte{9, 8, 7, 6}
	return
}

func sockaddr() {
	sa := unix.RawSockaddrInet4{Family: unix.AF_INET, Port: 80, Addr: [4]byte{127, 0, 0, 1}}
	fmt.Println(sa.Addr, sa.Addr[0], len(sa.Addr), cap(sa.Addr))
	copyOf := sa
	sa.Addr[1] = 5
	fmt.Println(sa.Addr, copyOf.Addr, sa == copyOf, sa.Addr == copyOf.Addr)
	set(&sa.Addr[2], 77)
	p := &sa.Addr
	p[3] = 99
	fmt.Println(sa.Addr, *p, sum(sa.Addr[:]), sum(sa.Addr[1:3]))
	s := sa.Addr[:]
	s[0] = 1
	fmt.Println(sa.Addr, s, first(sa.Addr), sa.Addr[0])
	fill(&sa.Addr)
	a := sa.Addr
	a[0] = 200
	fmt.Println(sa.Addr, a, a == sa.Addr)
	for i, v := range sa.Addr {
		sa.Addr[3-i] = v
	}
	fmt.Println(sa.Addr)
	sa.Addr = a
	fmt.Println(sa.Addr, sa.Addr == a)
	q := &sa
	q.Addr[0]++
	r := *q
	q.Addr[0]++
	fmt.Println(sa.Addr, r.Addr, build().Addr, build().Addr[2])
	fmt.Printf("%v %+v %d\n", sa, sa, unsafe.Sizeof(sa))
	m := map[unix.RawSockaddrInet4]int{sa: 1}
	m[r]++
	fmt.Println(len(m), m[sa], m[r])
	var i any = sa
	fmt.Println(i == any(sa), i.(unix.RawSockaddrInet4).Addr)
	f := reflect.ValueOf(&sa).Elem().FieldByName("Addr")
	f.Index(0).SetUint(3)
	fmt.Println(sa.Addr, f.Len(), f.Type())
}

func six() {
	var sa unix.RawSockaddrInet6
	sa.Addr = [16]byte{0: 0x20, 1: 0x01, 15: 1}
	list := []unix.RawSockaddrInet6{sa, sa}
	list[1].Addr[2] = 9
	for _, e := range list {
		e.Addr[3] = 7
		fmt.Println(e.Addr)
	}
	fmt.Println(list[0].Addr, list[1].Addr, list[0] == sa)
	arr := [2]unix.RawSockaddrInet6{sa}
	brr := arr
	arr[0].Addr[0] = 1
	fmt.Println(arr[0].Addr[0], brr[0].Addr[0], brr[1].Addr)
}

func uts() {
	var u unix.Utsname
	if err := unix.Uname(&u); err != nil {
		fmt.Println(err)
		return
	}
	host, _ := os.Hostname()
	fmt.Println(unix.ByteSliceToString(u.Sysname[:]), unix.ByteSliceToString(u.Nodename[:]) == host, len(u.Machine))
	v := u
	copy(v.Sysname[:], "Plan9\x00")
	fmt.Println(unix.ByteSliceToString(u.Sysname[:]), unix.ByteSliceToString(v.Sysname[:]), u == v)
}

func termios() {
	var t unix.Termios
	t.Iflag, t.Cc[unix.VMIN], t.Cc[unix.VTIME] = 1, 1, 2
	old := t
	t.Cc[unix.VMIN] = 0
	fmt.Println(t.Cc, old.Cc, t == old)
	c := &t.Cc[unix.VTIME]
	*c += 5
	fmt.Println(t.Cc[unix.VTIME], old.Cc[unix.VTIME])
}

func stat() {
	var st unix.Stat_t
	if err := unix.Stat("/", &st); err != nil {
		fmt.Println(err)
	}
	c := st
	fmt.Println(st.Mode&unix.S_IFMT == unix.S_IFDIR, c == st, unsafe.Sizeof(st))
}

func sock() {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM, 0)
	fmt.Println(err, unix.Bind(fd, &unix.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}))
	name, err := unix.Getsockname(fd)
	in := name.(*unix.SockaddrInet4)
	fmt.Println(err, in.Addr, in.Port > 0)
	in.Addr[3] = 2
	b := *in
	b.Addr[0] = 10
	fmt.Println(in.Addr, b.Addr)
}

func structs() {
	sockaddr()
	six()
	uts()
	termios()
	stat()
	sock()
	system()
}
