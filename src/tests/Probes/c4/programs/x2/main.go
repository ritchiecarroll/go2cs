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
type option struct{ store }

func main() { fmt.Println(option{}.N, io.EOF) }
