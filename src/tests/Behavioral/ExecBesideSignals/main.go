//go:build linux || darwin

// syscall.Exec for a program that is not there, and children, while signals arrive that must do nothing. macOS delivers a signal
// with the handler it reads at the last moment, so a handler that is taken away then for "ignored" ends the program: a program
// may change a signal to ignored once, as signal.Ignore does, and not at every Exec.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

func execNothing(times int) (err error) {
	for range times {
		err = syscall.Exec("/no/such/program", []string{"program"}, nil)
	}

	return err
}

// beside runs do while another goroutine raises a signal again and again.
func beside(what string, raise func() error, do func() error) {
	stop, stopped := make(chan bool), make(chan error)

	go func() {
		var err error

		for {
			select {
			case <-stop:
				stopped <- err
				return
			default:
				err = raise()
			}
		}
	}()

	err := do()
	stop <- true
	fmt.Println(what+":", err, <-stopped)
}

// afterIgnoringAll runs in a program that a shell started with SIGINT ignored. .NET has no handler of its own for SIGINT then, and
// for SIGABRT none after the first: it takes the one of another signal, and all of those are ignored now.
func afterIgnoringAll() {
	signal.Ignore()
	fmt.Println("a child of a program that ignores everything:", exec.Command("true").Run())
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGABRT)

	for _, s := range []syscall.Signal{syscall.SIGINT, syscall.SIGABRT, syscall.SIGABRT, syscall.SIGINT} {
		syscall.Kill(os.Getpid(), s)
		receive(c)
	}
}

func receive(c chan os.Signal) {
	select {
	case s := <-c:
		fmt.Println("Notify delivers", s)
	case <-time.After(10 * time.Second):
		fmt.Println("Notify delivers nothing")
	}
}

func main() {
	if len(os.Args) > 1 {
		afterIgnoringAll()
		return
	}

	r, w, err := os.Pipe()

	if err != nil {
		panic(err)
	}

	r.Close()
	write := func() error { _, err := w.Write([]byte("x")); return err }
	// Not as fast as it can: .NET queues every signal that it handles in a pipe, and a full one stops the program. Go ignores this
	// signal in the kernel.
	terminate := func() error { time.Sleep(20 * time.Microsecond); return syscall.Kill(os.Getpid(), syscall.SIGTERM) }
	manyExecs := func() error { return execNothing(30000) }

	manyChildren := func() (err error) {
		for range 300 {
			if e := exec.Command("true").Run(); e != nil {
				err = e
			}
		}

		return err
	}

	beside("Execs beside writes to a closed pipe", write, manyExecs)

	// Ignored by the program: the first Exec after it may change what the system knows, the others not.
	signal.Ignore(syscall.SIGPIPE, syscall.SIGTERM)
	execNothing(1)
	beside("Execs beside writes, SIGPIPE ignored", write, manyExecs)
	beside("Execs beside ignored SIGTERMs", terminate, manyExecs)
	beside("Children beside ignored SIGTERMs", terminate, manyChildren)
	fmt.Println("ignored:", signal.Ignored(syscall.SIGPIPE), signal.Ignored(syscall.SIGTERM))

	// A Notify ends the ignore, and an Exec that fails does not bring it back.
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGTERM)
	execNothing(1)
	fmt.Println("ignored:", signal.Ignored(syscall.SIGTERM), terminate())
	receive(c)

	me, _ := os.Executable()
	out, err := exec.Command("/bin/sh", "-c", `trap '' INT; exec "$0" again`, me).CombinedOutput()
	fmt.Printf("%s%v\n", out, err)
}
