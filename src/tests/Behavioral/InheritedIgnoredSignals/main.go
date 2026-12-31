// InheritedIgnoredSignals: a program started with a signal ignored. Go keeps that ignore only for SIGHUP and SIGINT;
// on the others it installs its handler over it, so signal.Ignored answers false and the signal does what it does by
// default: SIGQUIT reports and exits 2 (a shell script's `prog &` starts a program that way) and SIGTERM ends the
// program. The parent starts itself again under `sh -c "trap '' NAME; exec ..."`, once per case. The signals are the
// linux and darwin ones; elsewhere the program prints one line and stops.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

type probe struct {
	name   string
	number int
	mode   string
}

func main() {
	if len(os.Args) > 1 {
		child(os.Args[1], os.Args[2])
		return
	}

	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		fmt.Println("skipped: this system has no inherited ignored signals to read")
		return
	}

	exe, err := os.Executable()
	if err != nil {
		fmt.Println("os.Executable:", err)
		return
	}

	for _, p := range []probe{
		{"HUP", 1, "send"},
		{"INT", 2, "send"},
		{"QUIT", 3, "send"},
		{"QUIT", 3, "notify"},
		{"TERM", 15, "send"},
		{"TERM", 15, "notify"},
		{"WINCH", 28, "send"},
		{"INT", 2, "notify"},
	} {
		script := "trap '' " + p.name + `; exec "$0" "$@"`
		out, err := exec.Command("sh", "-c", script, exe, strconv.Itoa(p.number), p.mode).Output()
		fmt.Printf("%s %s: %sexit: %v\n", p.name, p.mode, out, err)
	}
}

// child prints what os/signal says of the signal, then sends it to itself. In "notify" mode it takes the signal
// first, then stops taking it and sends it once more, which shows what the signal does after signal.Stop.
func child(number, mode string) {
	n, err := strconv.Atoi(number)
	if err != nil {
		fmt.Println(err)
		return
	}
	sig := syscall.Signal(n)
	fmt.Println("ignored:", signal.Ignored(sig))

	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		fmt.Println(err)
		return
	}

	if mode == "notify" {
		c := make(chan os.Signal, 1)
		signal.Notify(c, sig)
		self.Signal(sig)
		select {
		case got := <-c:
			fmt.Println("received:", got)
		case <-time.After(5 * time.Second):
			fmt.Println("nothing received")
		}
		signal.Stop(c)
		fmt.Println("ignored after stop:", signal.Ignored(sig))
	}

	self.Signal(sig)
	time.Sleep(time.Second)
	fmt.Println("survived")
}
