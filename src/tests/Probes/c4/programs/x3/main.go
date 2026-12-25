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
type App store

func main() { fmt.Println(App{}.N, io.EOF) }
