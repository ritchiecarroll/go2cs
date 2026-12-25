package cmdutil

import (
	"fmt"
	"io"
	"os"
)

var Out io.Writer = os.Stdout
var Verbose = false
var depth int

const Prefix = "» "

func Logf(format string, args ...any) (n int) {
	if Verbose {
		n, _ = fmt.Fprintf(Out, Prefix+format+"\n", args...)
	}
	return
}
func Section(name string) func() {
	depth++
	fmt.Fprintln(Out, "begin", name, depth)
	return func() { fmt.Fprintln(Out, "end", name, depth); depth-- }
}
func Must[T any](v T, err error) T {
	if err != nil {
		panic(fmt.Errorf("must: %w", err))
	}
	return v
}
