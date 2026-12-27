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

// mark receives SIGUSR1, which says that the signals sent before it were handled, however busy the machine is.
var mark = make(chan os.Signal, 1)

// want sends s, for which the program has asked, and prints what arrives.
func want(what string, s syscall.Signal) {
	syscall.Kill(os.Getpid(), s)

	select {
	case g := <-got:
		fmt.Printf("%d %v, %s: %v\n", s, s, what, g)
	case <-time.After(25 * time.Second):
		fmt.Printf("%d %v, %s: nothing\n", s, s, what)
	}
}

// drop sends signals that nobody asked for: the program goes on, and none arrives.
func drop(what string, signals ...syscall.Signal) {
	for _, s := range signals {
		syscall.Kill(os.Getpid(), s)
	}

	syscall.Kill(os.Getpid(), syscall.SIGUSR1)
	<-mark

	select {
	case g := <-got:
		fmt.Printf("%s: %v\n", what, g)
	case <-time.After(time.Second):
		fmt.Printf("%s: nothing\n", what)
	}
}

func main() {
	if len(os.Args) > 1 {
		var s int
		fmt.Sscan(os.Args[1], &s)
		syscall.Kill(os.Getpid(), syscall.Signal(s))
		time.Sleep(25 * time.Second)
		return
	}

	signal.Notify(mark, syscall.SIGUSR1)

	// A write to a broken pipe: the error, and the signal for a program that asked.
	r, w, _ := os.Pipe()
	r.Close()
	_, err := w.Write([]byte("x"))
	fmt.Println(err)
	signal.Notify(got, syscall.SIGPIPE)
	_, err = w.Write([]byte("x"))
	fmt.Println(err, <-got)
	signal.Stop(got)

	signals := []syscall.Signal{syscall.SIGPIPE, syscall.SIGALRM, syscall.SIGXCPU, syscall.SIGXFSZ, syscall.SIGVTALRM, syscall.SIGIO, syscall.SIGPWR, 35, 50, 64}

	drop("no Notify", append(signals, syscall.SIGPROF)...)

	for _, s := range signals {
		signal.Notify(got, s)

		// Go drops a SIGPIPE from kill if the process started with SIGPIPE ignored, as under the test runner, and the thread that
		// takes it runs no goroutine (sigfwdgo). The one of a write, above, always arrives.
		if s != syscall.SIGPIPE {
			want("Notify", s)
		}
	}

	signal.Notify(got, syscall.SIGPROF)
	drop("Notify(SIGPROF), which is the profiler's", syscall.SIGPROF)

	signal.Stop(got)
	drop("Stop", signals...)

	for _, s := range signals {
		signal.Ignore(s)
	}

	drop("Ignore", signals...)

	for _, s := range []syscall.Signal{syscall.SIGABRT, syscall.SIGSTKFLT, syscall.SIGSYS} {
		signal.Notify(got, s)
		want("Notify", s)
		want("again", s)

		me, _ := os.Executable()
		err := exec.Command(me, fmt.Sprint(int(s))).Run()
		fmt.Printf("%d %v, no Notify: %v\n", s, s, err)

		signal.Ignore(s)
		drop("Ignore", s)
	}
}
