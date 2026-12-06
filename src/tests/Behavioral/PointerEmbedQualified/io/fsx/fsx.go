// Package fsx sits under a directory named io, so its namespace has a segment `io`.
package fsx

import "io/fs"

type Wrapped struct {
	*fs.PathError
	N int
}

func New(op string) Wrapped {
	return Wrapped{&fs.PathError{Op: op, Path: "fsx", Err: fs.ErrNotExist}, 1}
}
