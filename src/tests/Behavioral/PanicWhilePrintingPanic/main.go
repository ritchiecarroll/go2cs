package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// Go's runtime renders a panic value through its Error() or String() method before it prints the report
// (preprintpanics). If that method itself panics, the runtime throws a FATAL error instead of the panic report:
// "fatal error: panic while printing panic value: " and the inner panic's string, or "type T" for a value that is
// not a string. A program cannot read its own crash report, so it re-runs itself as a child for each case and
// prints the child's exit code and the first line of its standard error.

type badErr struct{}

func (badErr) Error() string { panic("inside Error") }

type nilErr struct{ msg string }

func (e *nilErr) Error() string { return e.msg }

type badStringer struct{}

func (badStringer) String() string { panic(errors.New("inside String")) }

func main() {
	switch os.Getenv("PANIC_PRINT_CHILD") {
	case "bad-error":
		panic(badErr{})
	case "nil-pointer-error":
		var e *nilErr
		panic(e)
	case "bad-stringer":
		panic(badStringer{})
	case "control":
		panic(errors.New("an ordinary error"))
	case "":
		for _, c := range []string{"bad-error", "nil-pointer-error", "bad-stringer", "control"} {
			run(c)
		}
	}
}

func run(c string) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "PANIC_PRINT_CHILD="+c, "GOTRACEBACK=single")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := -1
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	}
	first := ""
	if scanner := bufio.NewScanner(&stderr); scanner.Scan() {
		first = scanner.Text()
	}
	fmt.Printf("%s: exit %d: %s\n", c, code, first)
}
