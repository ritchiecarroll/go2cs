package main

import (
	"fmt"
	"io"
	"io/fs"
)

type store struct {
	N int
	F fs.FileInfo
}
type App store

func main() { fmt.Println(App{}.N, io.EOF) }
