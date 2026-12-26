//go:build linux

// The signals a program ignores, and those it was started with ignored (as nohup and a shell's `&` start one). Go keeps an
// inherited ignore for SIGHUP and SIGINT until a Notify and catches every other signal, whatever it inherited; and a child
// inherits what its parent ignores, whether posix_spawn or a list of system calls starts it.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

func child(name string) {
	for _, sys := range []*syscall.SysProcAttr{nil, {Pdeathsig: syscall.SIGTERM}} {
		c := exec.Command("grep", "SigIgn", "/proc/self/status")
		c.SysProcAttr = sys
		out, err := c.CombinedOutput()
		fmt.Printf("%s: %s %v\n", name, strings.Fields(string(out))[1], err)
	}
}

// startedIgnoring is the program again, started by a shell that ignores s.
func startedIgnoring(s syscall.Signal) {
	fmt.Println("ignored:", signal.Ignored(s))
	child("child")

	syscall.Kill(os.Getpid(), s)
	time.Sleep(time.Second)
	fmt.Println("alive")

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, s)
	child("after Notify")
	syscall.Kill(os.Getpid(), s)

	select {
	case <-ch:
		fmt.Println("delivered")
	case <-time.After(10 * time.Second):
		fmt.Println("not delivered")
	}

	signal.Reset(s)
	child("after Reset")
}

func main() {
	if len(os.Args) > 1 {
		var s int
		fmt.Sscan(os.Args[1], &s)
		startedIgnoring(syscall.Signal(s))
		return
	}

	child("plain")

	me, _ := os.Executable()

	started := []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGUSR1, syscall.SIGCHLD, syscall.SIGTSTP, syscall.SIGWINCH}
	outputs := make([]string, len(started))
	var all sync.WaitGroup

	for i, s := range started {
		all.Add(1)
		go func() {
			defer all.Done()
			out, err := exec.Command("/bin/sh", "-c", fmt.Sprintf("trap '' %d; exec '%s' %d 2>/dev/null", s, me, s)).Output()
			outputs[i] = fmt.Sprintf("== started with %v ignored: %v\n%s", s, err, out)
		}()
	}

	all.Wait()
	fmt.Print(strings.Join(outputs, ""))

	for _, s := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGPIPE, syscall.SIGWINCH, syscall.SIGURG, syscall.SIGCHLD} {
		signal.Ignore(s)
		child("Ignore " + s.String())
		signal.Reset(s)
		child("Reset " + s.String())
	}

	signal.Ignore()
	child("Ignore all")
}
