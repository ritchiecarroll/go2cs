//go:build linux || darwin

// What a Unix program does with a signal, and what the programs it starts inherit: Linux and macOS alike. Go catches every
// signal at its start but SIGHUP and SIGINT that it was started with ignored; a child, and a program that syscall.Exec puts in
// its place, start with the signals ignored that the program ignores, and no others.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

var me, _ = os.Executable()

// ignored is a program that prints the signals it was started with ignored. Perl reads them from the system and changes none.
var ignored = []string{"perl", "-e", `for (sort keys %SIG) { print "$_ " if $SIG{$_} eq "IGNORE" && $_ !~ /^(FPE|CLD)$/ } print "\n"`}

func child(what string) {
	out, err := exec.Command(ignored[0], ignored[1:]...).CombinedOutput()
	fmt.Printf("%s: [%s] %v\n", what, strings.TrimSpace(string(out)), err)
}

// started runs this program again with the signals named ignored.
func started(names string, args ...string) {
	c := exec.Command("/bin/sh", append([]string{"-c", "trap '' " + names + `; exec "$0" "$@"`, me}, args...)...)
	out, err := c.Output()
	fmt.Printf("== started with %s ignored, %v: %v\n%s", names, args, err, out)
}

func send(s syscall.Signal) {
	syscall.Kill(os.Getpid(), s)
	time.Sleep(time.Second)
}

func receive(what string, c chan os.Signal) {
	select {
	case s := <-c:
		fmt.Println(what, "delivers", s)
	case <-time.After(10 * time.Second):
		fmt.Println(what, "delivers nothing")
	}
}

var named = map[string]syscall.Signal{"HUP": syscall.SIGHUP, "INT": syscall.SIGINT, "QUIT": syscall.SIGQUIT, "TERM": syscall.SIGTERM, "ABRT": syscall.SIGABRT, "SYS": syscall.SIGSYS, "USR2": syscall.SIGUSR2}

func again(args []string) {
	switch args[0] {
	case "die": // nothing is asked for
		send(named[args[1]])
		fmt.Println("alive")
	case "inherit":
		s := named[args[1]]
		fmt.Println("ignored:", signal.Ignored(s))
		child("child")
		c := make(chan os.Signal, 1)
		signal.Notify(c, s)
		child("after Notify")
		send(s)
		receive("Notify", c)
		signal.Reset(s)
		child("after Reset")
	case "exec":
		if len(args) > 1 {
			signal.Ignore(named[args[1]])
			fmt.Println(syscall.Exec("/no/such/program", []string{"x"}, os.Environ()))
			signal.Reset(named[args[1]])
			send(named[args[1]])
			fmt.Println("not reached")
		}
		signal.Ignore(syscall.SIGTERM, syscall.SIGALRM)
		signal.Notify(make(chan os.Signal, 1), syscall.SIGINT)
		perl, _ := exec.LookPath("perl")
		fmt.Println(syscall.Exec(perl, ignored, os.Environ()))
	}
}

// execWhileWriting calls Exec for a program that is not there while another goroutine writes to a closed pipe. Each write
// raises SIGPIPE, which must not end the program, before an Exec or during one.
func execWhileWriting() {
	r, w, err := os.Pipe()

	if err != nil {
		panic(err)
	}

	r.Close()
	stop, stopped := make(chan bool), make(chan error)

	go func() {
		var err error

		for {
			select {
			case <-stop:
				stopped <- err
				return
			default:
				_, err = w.Write([]byte("x"))
			}
		}
	}()

	for range 3000 {
		err = syscall.Exec("/no/such/program", []string{"program"}, nil)
	}

	stop <- true
	fmt.Println("Exec beside writes to a closed pipe:", err, <-stopped)
}

func main() {
	if len(os.Args) > 1 {
		again(os.Args[1:])
		return
	}

	child("plain")
	execWhileWriting()

	for _, n := range []string{"QUIT", "TERM", "SYS", "USR2"} {
		started(n, "die", n)
	}

	for _, n := range []string{"HUP", "INT", "QUIT", "TERM"} {
		started(n, "inherit", n)
	}

	started("QUIT HUP", "exec")
	started("QUIT HUP", "exec", "TERM")

	for _, s := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGPIPE, syscall.SIGWINCH, syscall.SIGALRM} {
		signal.Ignore(s)
		child("Ignore " + s.String())
	}

	signal.Ignore(syscall.SIGCHLD) // the system reaps the children, and a wait finds none
	fmt.Println(exec.Command("true").Run())
	signal.Notify(make(chan os.Signal, 1), syscall.SIGCHLD)
	fmt.Println(exec.Command("true").Run())

	// Each of these is dropped without a Notify and delivered with one. A channel for each: Go's runtime sends itself SIGURG to
	// interrupt a goroutine, and a channel that hears it still would give that one in the place of the next.
	for _, s := range []syscall.Signal{syscall.SIGALRM, syscall.SIGVTALRM, syscall.SIGXCPU, syscall.SIGXFSZ, syscall.SIGIO, syscall.SIGURG, syscall.SIGUSR1, syscall.SIGPROF} {
		send(s)
		c := make(chan os.Signal, 1)
		signal.Notify(c, s)

		if s == syscall.SIGPROF { // the profiler's
			send(s)
			fmt.Println(len(c))
			continue
		}

		syscall.Kill(os.Getpid(), s)
		receive("Notify", c)
	}

	// A command without a standard input, output or error: the descriptors are closed.
	p, err := os.StartProcess("/bin/sh", []string{"sh", "-c", "cat || echo no input; echo x >&2 || echo no error output"}, &os.ProcAttr{Files: []*os.File{nil, os.Stdout, nil}})

	if err == nil {
		_, err = p.Wait()
	}

	fmt.Println(err)
}
