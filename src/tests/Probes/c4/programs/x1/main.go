package main

import (
	"fmt"
	"io"
	"io/fs"
)

type store struct {
	N int
	fs.FileInfo
}

func main() { fmt.Println(store{}.N, io.EOF) }
