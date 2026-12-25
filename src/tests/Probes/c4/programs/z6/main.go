package main

import (
	"io/fs"
	"bytes"
)

type store struct {
	bytes.Buffer
	fs.FileInfo
	N int
}

type App store

func (s store) Write(p []byte) (n int, err error) { return 0, nil }

func main() { println(store{}.N) }
