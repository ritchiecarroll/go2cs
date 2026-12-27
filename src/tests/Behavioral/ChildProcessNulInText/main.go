// A text that goes to the system ends at its first NUL there, so Go refuses to start a program when its name, one of
// its arguments, one of its environment entries or its directory holds one: "invalid argument", and nothing starts.
// A child that starts all the same prints what it got, so a text that was cut off shows.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

const marker = "CHILD_NUL_TEXT"

func child() {
	dir, _ := os.Getwd()
	fmt.Printf("  started: args %q, marker %q, directory is root: %t\n", os.Args[1:], os.Getenv(marker), dir == string(os.PathSeparator))
}

func answer(what string, err error) {
	switch {
	case err == nil:
		fmt.Printf("%s: no error\n", what)
	case errors.Is(err, syscall.EINVAL):
		fmt.Printf("%s: invalid argument\n", what)
	default:
		fmt.Printf("%s: another error\n", what)
	}
}

// startProcess starts the program with os.StartProcess and waits for it.
func startProcess(what, name string, args []string, attr os.ProcAttr) {
	attr.Files = []*os.File{nil, os.Stdout, os.Stderr}
	p, err := os.StartProcess(name, args, &attr)

	if err == nil {
		_, err = p.Wait()
	}

	answer("os.StartProcess, "+what, err)
}

// run starts the program with os/exec and waits for it.
func run(what string, cmd *exec.Cmd) {
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	answer("exec.Cmd, "+what, cmd.Run())
}

func main() {
	if len(os.Args) > 1 {
		child()
		return
	}

	self, err := os.Executable()

	if err != nil {
		panic(err)
	}

	env := append(os.Environ(), marker+"=whole")
	args := []string{self, "one", "two"}

	startProcess("no NUL", self, args, os.ProcAttr{Env: env})
	startProcess("name", self+"\x00x", args, os.ProcAttr{Env: env})
	startProcess("argument", self, []string{self, "one", "a\x00b"}, os.ProcAttr{Env: env})
	startProcess("first argument", self, []string{self + "\x00x", "one"}, os.ProcAttr{Env: env})
	startProcess("environment", self, args, os.ProcAttr{Env: append(os.Environ(), marker+"=c\x00d")})
	startProcess("directory", self, args, os.ProcAttr{Env: env, Dir: "/\x00x"})

	// With a SysProcAttr, os.StartProcess does not look at the directory itself: the call that starts the child does.
	startProcess("directory with Sys", self, args, os.ProcAttr{Env: env, Dir: "/\x00x", Sys: &syscall.SysProcAttr{}})

	cmd := exec.Command(self, "one", "two")
	cmd.Env = env
	run("no NUL", cmd)

	cmd = exec.Command(self, "one", "a\x00b")
	cmd.Env = env
	run("argument", cmd)

	cmd = exec.Command(self, "one", "two")
	cmd.Env, cmd.Dir = env, "/\x00x"
	run("directory", cmd)

	// os/exec refuses this one itself, with an error of its own.
	cmd = exec.Command(self, "one", "two")
	cmd.Env = append(os.Environ(), marker+"=c\x00d")
	err = cmd.Run()
	fmt.Println("exec.Cmd, environment:", err)

	// Which error a name gives depends on the system: Windows looks for the file first.
	cmd = exec.Command(self+"\x00x", "one", "two")
	cmd.Stdout = os.Stdout
	err = cmd.Run()
	fmt.Println("exec.Cmd, name: refused:", err != nil && !strings.Contains(err.Error(), "exit status"))
}
