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
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

func child(name string) {
	for _, sys := range []*syscall.SysProcAttr{nil, {Pdeathsig: syscall.SIGTERM}} {
		c := exec.Command("grep", "SigIgn", "/proc/self/status")
		c.SysProcAttr = sys
		out, err := c.CombinedOutput()
		fmt.Printf("%s: %s %v\n", name, strings.Fields(string(out))[1], err)
	}
}

// blocked starts children from a thread that blocks SIGUSR1 and SIGTERM: they start with the thread's mask.
func blocked() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const setMask = 2
	var set, old uint64 = 1<<(syscall.SIGUSR1-1) | 1<<(syscall.SIGTERM-1), 0
	syscall.RawSyscall6(syscall.SYS_RT_SIGPROCMASK, setMask, uintptr(unsafe.Pointer(&set)), uintptr(unsafe.Pointer(&old)), 8, 0, 0)
	defer func() {
		syscall.RawSyscall6(syscall.SYS_RT_SIGPROCMASK, setMask, uintptr(unsafe.Pointer(&old)), 0, 8, 0, 0)
	}()

	for _, sys := range []*syscall.SysProcAttr{nil, {Pdeathsig: syscall.SIGTERM}} {
		c := exec.Command("grep", "SigBlk", "/proc/self/status")
		c.SysProcAttr = sys
		out, err := c.CombinedOutput()
		fmt.Printf("blocked: %s %v\n", strings.Fields(string(out))[1], err)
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

// replaced is the program again, which puts grep in its place: grep starts with the signals ignored that the program ignores. An
// Exec that fails leaves the program as it was.
func replaced(ignore bool) {
	if ignore {
		signal.Ignore(syscall.SIGTERM, syscall.SIGALRM, syscall.SIGPIPE)
		signal.Notify(make(chan os.Signal, 1), syscall.SIGQUIT, syscall.SIGUSR2)
	}

	fmt.Println(syscall.Exec("/no/such/program", []string{"program"}, os.Environ()))
	child("child")
	grep, _ := exec.LookPath("grep")
	fmt.Println(syscall.Exec(grep, []string{"grep", "Sig[BI]", "/proc/self/status"}, os.Environ()))
}

func main() {
	if len(os.Args) > 2 {
		replaced(os.Args[2] == "ignore")
		return
	}

	if len(os.Args) > 1 {
		var s int
		fmt.Sscan(os.Args[1], &s)
		startedIgnoring(syscall.Signal(s))
		return
	}

	child("plain")
	blocked()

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

	for _, how := range []string{"plain", "ignore"} {
		for _, inherited := range []string{"", "trap '' 1 3 15; "} {
			out, err := exec.Command("/bin/sh", "-c", fmt.Sprintf("%sexec '%s' exec %s", inherited, me, how)).Output()
			fmt.Printf("== Exec, %s, after %q: %v\n%s", how, inherited, err, out)
		}
	}

	for _, s := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGPIPE, syscall.SIGWINCH, syscall.SIGURG, syscall.SIGCHLD} {
		signal.Ignore(s)
		child("Ignore " + s.String())
		signal.Reset(s)
		child("Reset " + s.String())
	}

	signal.Ignore()
	child("Ignore all")
}
