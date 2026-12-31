// Go ends each position in the text of a goroutine's stack with the offset of the call in its function's code:
//
//	main.outer(...)
//		/tmp/main.go:28 +0x1d
//
// The number depends on the code generator, so this row compares only that it is there, for each function of this
// package. The functions are kept out of line, because Go prints no offset for an inlined one.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
)

var position = regexp.MustCompile(`^\t.+\.go:[0-9]+ \+0x[0-9a-f]+$`)

// report prints the package's functions in the stack's order, each with what its position line looks like.
func report(name, stack string) {
	fmt.Println(name)
	lines := strings.Split(strings.TrimSpace(stack), "\n")

	for i, line := range lines {
		created := strings.HasPrefix(line, "created by ")
		function := strings.TrimPrefix(line, "created by ")

		if !strings.HasPrefix(function, "main.") && !strings.HasPrefix(function, "panic(") {
			continue
		}

		if created {
			function, _, _ = strings.Cut(function, " in goroutine")
		} else {
			function = function[:strings.LastIndex(function, "(")]
		}

		fmt.Printf("  %s created=%t offset=%t\n", function, created, i+1 < len(lines) && position.MatchString(lines[i+1]))
	}
}

//go:noinline
func outer() string { return inner() + "" }

//go:noinline
func inner() string {
	buf := make([]byte, 1<<16)
	return string(buf[:runtime.Stack(buf, false)])
}

type reader struct{ text string }

//go:noinline
func (r *reader) read() { r.text = string(debug.Stack()) }

//go:noinline
func depth(n int, r *reader) {
	if n > 0 {
		depth(n-1, r)
		return
	}
	r.read()
}

//go:noinline
func fails() { panic(errors.New("failed")) }

//go:noinline
func recovers() (stack string) {
	defer func() {
		stack = string(debug.Stack())
		recover()
	}()
	fails()
	return ""
}

//go:noinline
func starts(done chan string) {
	go func() {
		done <- outer()
	}()
}

//go:noinline
func cleanup() { panic("second") }

//go:noinline
func crashes() {
	defer func() { cleanup() }()
	fails()
}

func main() {
	if len(os.Args) > 1 {
		crashes()
	}

	report("runtime.Stack", outer())

	var r reader
	depth(3, &r)
	report("debug.Stack", r.text)

	report("in a deferred call", recovers())

	done := make(chan string)
	starts(done)
	report("in a goroutine", <-done)

	out, err := exec.Command(os.Args[0], "crash").CombinedOutput()
	fmt.Println(err)
	report("in a crash", string(out))
}
