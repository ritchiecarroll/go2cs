package main

import (
	"io/fs"
	"bytes"
)

type store struct {
	*bytes.Buffer
	F fs.FileInfo
	N int
}

type App store

func main() { println(store{}.N) }
