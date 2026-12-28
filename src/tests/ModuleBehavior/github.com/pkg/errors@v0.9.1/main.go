// The sample program for github.com/pkg/errors v0.9.1: a cause under two wraps, and the first function of its stack.
package main

import (
	stderrors "errors"
	"fmt"
	"io"

	"github.com/pkg/errors"
)

func read() error { return errors.Wrap(io.ErrUnexpectedEOF, "read header") }

func main() {
	err := errors.WithMessagef(read(), "file %d", 7)
	fmt.Println(err)
	fmt.Println(errors.Cause(err) == io.ErrUnexpectedEOF, stderrors.Is(err, io.ErrUnexpectedEOF))
	var st interface{ StackTrace() errors.StackTrace }
	fmt.Println(stderrors.As(err, &st))
	fmt.Printf("%n %d\n", st.StackTrace()[0], st.StackTrace()[0])
	fmt.Println(errors.Wrap(nil, "nothing") == nil)
}
