package main

import (
	"bytes"
	"fmt"

	"example.com/f1/lib"
)

type Alias = lib.ReadWriter
type W struct{}

func (W) Write(p []byte) (int, error) { return 42, nil }

type T struct {
	Alias
	W
}

func main() {
	b := &bytes.Buffer{}
	b.WriteString("hello")
	p := make([]byte, 5)
	t := T{Alias: Alias{b}}
	n, _ := t.Read(p)
	m, _ := t.Write(p)
	fmt.Println(n, m, string(p))
}
