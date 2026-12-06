// Package wrap imports io and io/fs, so `io` is also a file alias.
package wrap

import (
	"io"
	"io/fs"
)

type Wrapped struct {
	*fs.PathError
	N int
}

func New(op string) Wrapped {
	return Wrapped{&fs.PathError{Op: op, Path: "wrap", Err: io.EOF}, 2}
}
