package main

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func epoll() {
	e, err := unix.EpollCreate1(0)
	var fds [2]int
	unix.Pipe(fds[:])
	ev := unix.EpollEvent{Events: unix.EPOLLIN, Fd: int32(fds[0]), Pad: 7}
	fmt.Println(err, unix.EpollCtl(e, unix.EPOLL_CTL_ADD, fds[0], &ev))
	unix.Write(fds[1], []byte("x"))
	var got [4]unix.EpollEvent
	n, err := unix.EpollWait(e, got[:], 1000)
	fmt.Println(n, err, got[0].Fd == int32(fds[0]), got[0].Pad, got[0] == ev)
}

func system() {
	epoll()
	sa := unix.RawSockaddrInet4{Addr: [4]byte{1}}
	copy(sa.Zero[:], "zeros")
	fmt.Println(sa.Zero, string(sa.Zero[:5]))
}
