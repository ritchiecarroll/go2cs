//go:build linux

package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

func try(name string, f func()) {
	if len(os.Args) > 1 && os.Args[1] != name {
		return
	}
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 150 {
				s = s[:150]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	f()
}

func pair() (int, int) {
	p, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_DGRAM, 0)
	if err != nil {
		panic(err)
	}
	return p[0], p[1]
}

func msg(trap uintptr, fd int, m *syscall.Msghdr) (int, syscall.Errno) {
	n, _, e := syscall.Syscall(trap, uintptr(fd), uintptr(unsafe.Pointer(m)), 0)
	return int(n), e
}

// The header is the connection's first field: another goroutine sets a different field while the read blocks.
type firstField struct {
	msg    syscall.Msghdr
	closed bool
	count  int
}

// The header is not the first field.
type laterField struct {
	count int
	msg   syscall.Msghdr
	state int
}

// Everything one read needs in one struct, as a pooled reader keeps it.
type pooled struct {
	msg syscall.Msghdr
	iov syscall.Iovec
	rsa syscall.RawSockaddrAny
	buf [64]byte
	oob [64]byte
}

type addressed struct {
	id  int
	rsa syscall.RawSockaddrInet4
}

type mmsg struct {
	hdr syscall.Msghdr
	n   uint32
	_   [4]byte
}

func main() {
	try("first field", func() {
		a, b := pair()
		c := &firstField{}
		buf := make([]byte, 16)
		iov := syscall.Iovec{Base: &buf[0], Len: 16}
		c.msg.Iov, c.msg.Iovlen = &iov, 1
		var rsa syscall.RawSockaddrAny
		c.msg.Name, c.msg.Namelen = (*byte)(unsafe.Pointer(&rsa)), syscall.SizeofSockaddrAny
		done := make(chan int)
		go func() { n, _ := msg(syscall.SYS_RECVMSG, b, &c.msg); done <- n }()
		time.Sleep(300 * time.Millisecond)
		c.closed, c.count = true, 7
		syscall.Write(a, []byte("hello"))
		n := <-done
		fmt.Println("first field", n, string(buf[:n]), c.msg.Namelen, c.closed, c.count)
	})
	try("struct token", func() {
		a, b := pair()
		c := &firstField{}
		buf := make([]byte, 16)
		iov := syscall.Iovec{Base: &buf[0], Len: 16}
		c.msg.Iov, c.msg.Iovlen = &iov, 1
		var rsa syscall.RawSockaddrAny
		c.msg.Name, c.msg.Namelen = (*byte)(unsafe.Pointer(&rsa)), syscall.SizeofSockaddrAny
		done := make(chan int)
		fmt.Println(uintptr(unsafe.Pointer(c)) == uintptr(unsafe.Pointer(&c.msg)))
		go func() {
			n, _, _ := syscall.Syscall(syscall.SYS_RECVMSG, uintptr(b), uintptr(unsafe.Pointer(c)), 0)
			done <- int(n)
		}()
		time.Sleep(300 * time.Millisecond)
		c.closed, c.count = true, 7
		syscall.Write(a, []byte("hello"))
		n := <-done
		fmt.Println("struct token", n, string(buf[:n]), c.msg.Namelen, c.closed, c.count)
	})
	try("counter", func() {
		a, b := pair()
		c := &firstField{}
		buf := make([]byte, 16)
		iov := syscall.Iovec{Base: &buf[0], Len: 16}
		var rsa syscall.RawSockaddrAny
		stop, stopped := make(chan bool), make(chan int)
		go func() {
			n := 0
			for {
				select {
				case <-stop:
					stopped <- n
					return
				default:
					c.count++
					n++
				}
			}
		}()
		for range 2000 {
			c.msg = syscall.Msghdr{Iov: &iov, Iovlen: 1, Name: (*byte)(unsafe.Pointer(&rsa)), Namelen: syscall.SizeofSockaddrAny}
			syscall.Write(a, []byte("hello"))
			if n, _ := msg(syscall.SYS_RECVMSG, b, &c.msg); n != 5 || c.msg.Namelen != 0 {
				fmt.Println("bad", n, c.msg.Namelen)
			}
		}
		stop <- true
		n := <-stopped
		fmt.Println("counter lost", n-c.count)
	})
	try("later field", func() {
		a, b := pair()
		c := &laterField{}
		buf := make([]byte, 16)
		iov := syscall.Iovec{Base: &buf[0], Len: 16}
		c.msg.Iov, c.msg.Iovlen = &iov, 1
		var rsa syscall.RawSockaddrAny
		c.msg.Name, c.msg.Namelen = (*byte)(unsafe.Pointer(&rsa)), syscall.SizeofSockaddrAny
		done := make(chan int)
		go func() { n, _ := msg(syscall.SYS_RECVMSG, b, &c.msg); done <- n }()
		time.Sleep(300 * time.Millisecond)
		c.count, c.state = 7, 8
		syscall.Write(a, []byte("hello"))
		n := <-done
		fmt.Println("later field", n, string(buf[:n]), c.msg.Namelen, c.count, c.state)
	})
	try("one struct", func() {
		a, b := pair()
		p := &pooled{}
		p.iov.Base, p.iov.Len = &p.buf[0], uint64(len(p.buf))
		p.msg.Iov, p.msg.Iovlen = &p.iov, 1
		p.msg.Name, p.msg.Namelen = (*byte)(unsafe.Pointer(&p.rsa)), syscall.SizeofSockaddrAny
		p.msg.Control, p.msg.Controllen = &p.oob[0], uint64(len(p.oob))
		syscall.Write(a, []byte("pooled"))
		n, e := msg(syscall.SYS_RECVMSG, b, &p.msg)
		fmt.Println("one struct", n, e, string(p.buf[:n]), p.msg.Controllen)
	})
	try("header and buffer list", func() {
		a, b := pair()
		p := &pooled{}
		buf := make([]byte, 16)
		p.iov.Base, p.iov.Len = &buf[0], 16
		p.msg.Iov, p.msg.Iovlen = &p.iov, 1
		syscall.Write(a, []byte("two"))
		n, e := msg(syscall.SYS_RECVMSG, b, &p.msg)
		fmt.Println("header and buffer list", n, e, string(buf[:n]))
	})
	try("one address, many messages", func() {
		s, _ := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
		r, _ := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
		syscall.Bind(r, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}})
		sa, _ := syscall.Getsockname(r)
		to := &addressed{id: 1}
		to.rsa.Family = syscall.AF_INET
		port := sa.(*syscall.SockaddrInet4).Port
		pb := (*[2]byte)(unsafe.Pointer(&to.rsa.Port))
		pb[0], pb[1] = byte(port>>8), byte(port)
		to.rsa.Addr = [4]byte{127, 0, 0, 1}
		data := []byte("abc")
		vs := make([]syscall.Iovec, 3)
		ms := make([]mmsg, 3)
		for i := range ms {
			vs[i].Base, vs[i].Len = &data[i], 1
			ms[i].hdr.Iov, ms[i].hdr.Iovlen = &vs[i], 1
			ms[i].hdr.Name, ms[i].hdr.Namelen = (*byte)(unsafe.Pointer(&to.rsa)), syscall.SizeofSockaddrInet4
		}
		n, _, e := syscall.Syscall6(307, uintptr(s), uintptr(unsafe.Pointer(&ms[0])), 3, 0, 0, 0)
		fmt.Println("sendmmsg", int(n), e, ms[0].n, ms[1].n, ms[2].n)
		for range 3 {
			b := make([]byte, 4)
			n, _, _ := syscall.Recvfrom(r, b, 0)
			fmt.Print(string(b[:n]))
		}
		fmt.Println()
	})
	try("buffers in reverse", func() {
		a, b := pair()
		data := make([][]byte, 3)
		vs := make([]syscall.Iovec, 3)
		ms := make([]mmsg, 3)
		for i := range ms {
			data[i] = make([]byte, 4)
			k := 2 - i
			vs[k].Base, vs[k].Len = &data[i][0], 4
			ms[i].hdr.Iov, ms[i].hdr.Iovlen = &vs[k], 1
		}
		for _, s := range []string{"x", "yy", "zzz"} {
			syscall.Write(a, []byte(s))
		}
		n, _, e := syscall.Syscall6(syscall.SYS_RECVMMSG, uintptr(b), uintptr(unsafe.Pointer(&ms[0])), 3, 0, 0, 0)
		fmt.Println("reverse", int(n), e, string(data[0][:ms[0].n]), string(data[1][:ms[1].n]), string(data[2][:ms[2].n]))
	})
	try("moved memory", func() {
		a, b := pair()
		bad := 0
		for i := range 40 {
			var m syscall.Msghdr
			buf := make([]byte, 100)
			iov := []syscall.Iovec{{Base: &buf[10], Len: 5}, {Base: &buf[50], Len: 5}}
			m.Iov, m.Iovlen = &iov[0], 2
			done := make(chan int)
			go func() { n, _ := msg(syscall.SYS_RECVMSG, b, &m); done <- n }()
			garbage := [][]byte{}
			for range 200 {
				garbage = append(garbage, make([]byte, 100))
			}
			runtime.GC()
			syscall.Write(a, []byte("0123456789"))
			if n := <-done; n != 10 || string(buf[10:15]) != "01234" || string(buf[50:55]) != "56789" || len(garbage) != 200 {
				bad += 1 + i - i
			}
		}
		fmt.Println("moved memory: bad", bad)
	})
	try("one list, two readers", func() {
		a1, b1 := pair()
		a2, b2 := pair()
		x, y := make([]byte, 8), make([]byte, 8)
		vs := make([]syscall.Iovec, 2)
		vs[0].Base, vs[0].Len = &x[0], 8
		done := make(chan int)
		read := func(fd, i int) {
			n, _, _ := syscall.Syscall(syscall.SYS_READV, uintptr(fd), uintptr(unsafe.Pointer(&vs[i])), 1)
			done <- int(n)
		}
		go read(b1, 0)
		time.Sleep(200 * time.Millisecond)
		vs[1].Base, vs[1].Len = &y[0], 8
		go read(b2, 1)
		time.Sleep(100 * time.Millisecond)
		syscall.Write(a1, []byte("one"))
		n := <-done
		syscall.Write(a2, []byte("four"))
		m := <-done
		fmt.Println("two readers", string(x[:n]), string(y[:m]), vs[1].Len, vs[1].Base == &y[0])
	})
}
