package main

import (
	"io/fs"
	"bytes"
	"fmt"
)

type store struct {
	bytes.Buffer
	fs.FileInfo
	N int
}

type App store

func use() { var x App; fmt.Println(&x.N) }

func main() { println(store{}.N) }
