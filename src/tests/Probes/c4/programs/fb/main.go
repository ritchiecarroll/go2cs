package main

import (
	"example.com/fb/lib"
	"io/fs"
)

type S struct {
	lib.I
	fs.FileInfo
}

func (S) Close() error { return nil }

func main() { println(S{}.Close() == nil) }
