// The sample program for go.uber.org/multierr v1.11.0: errors joined, printed both ways, found again and taken apart.
package main

import (
	"errors"
	"fmt"
	"io"

	"go.uber.org/multierr"
)

func steps() (err error) {
	defer multierr.AppendInvoke(&err, multierr.Invoke(func() error { return errors.New("close failed") }))
	return multierr.Append(io.ErrUnexpectedEOF, nil)
}

func main() {
	err := multierr.Combine(nil, steps(), errors.New("third"))
	fmt.Println(err)
	fmt.Printf("%+v\n", err)
	fmt.Println(len(multierr.Errors(err)), errors.Is(err, io.ErrUnexpectedEOF), multierr.Combine(nil, nil) == nil)
}
