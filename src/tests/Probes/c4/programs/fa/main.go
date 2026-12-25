package main

import (
	"example.com/fa/lib"
	"io/fs"
)

type S struct {
	lib.B
	fs.FileInfo
}

func (S) Close() error { return nil }

func main() { println(S{}.Close() == nil) }
