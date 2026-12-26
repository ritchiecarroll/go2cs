//go:build linux

// The signals beside the everyday ones: SIGABRT, SIGPIPE, SIGALRM and the rest, and the real-time ones. Go catches each at its
// start: Notify delivers it, and without a Notify it is dropped, or it prints the goroutines and ends the program with status 2.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

var got = make(chan os.Signal, 1)

// send sends s to this process; wait is how long to wait for its delivery.
func send(what string, s syscall.Signal, wait time.Duration) {
	syscall.Kill(os.Getpid(), s)

	select {
	case g := <-got:
		fmt.Printf("%d %v, %s: %v\n", s, s, what, g)
	case <-time.After(wait):
		fmt.Printf("%d %v, %s: nothing\n", s, s, what)
	}
}

func main() {
	if len(os.Args) > 1 {
		var s int
		fmt.Sscan(os.Args[1], &s)
		syscall.Kill(os.Getpid(), syscall.Signal(s))
		time.Sleep(10 * time.Second)
		return
	}

	// A write to a broken pipe: the error, and the signal for a program that asked.
	r, w, _ := os.Pipe()
	r.Close()
	_, err := w.Write([]byte("x"))
	fmt.Println(err)
	signal.Notify(got, syscall.SIGPIPE)
	_, err = w.Write([]byte("x"))
	fmt.Println(err, <-got)
	signal.Stop(got)

	const short, long = 100 * time.Millisecond, 10 * time.Second

	for _, s := range []syscall.Signal{syscall.SIGPIPE, syscall.SIGALRM, syscall.SIGXCPU, syscall.SIGXFSZ, syscall.SIGVTALRM, syscall.SIGIO, syscall.SIGPWR, 35, 50, 64} {
		send("no Notify", s, short)
		signal.Notify(got, s)
		send("Notify", s, long)
		signal.Stop(got)
		send("Stop", s, short)
		signal.Ignore(s)
		send("Ignore", s, short)
	}

	for _, s := range []syscall.Signal{syscall.SIGABRT, syscall.SIGSTKFLT, syscall.SIGSYS} {
		signal.Notify(got, s)
		send("Notify", s, long)
		send("again", s, long)
		signal.Ignore(s)
		send("Ignore", s, short)

		me, _ := os.Executable()
		err := exec.Command(me, fmt.Sprint(int(s))).Run()
		fmt.Printf("%d %v, no Notify: %v\n", s, s, err)
	}
}
