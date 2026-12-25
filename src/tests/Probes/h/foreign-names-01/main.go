package main

import (
	"fmt"

	"example.com/alias1/cell"
	"example.com/alias1/tty"
)

type wrap struct {
	cell.Tty
	n int
}

func (w *wrap) Start() error { w.n++; return w.Tty.Start() }

var _ cell.Tty = &wrap{}

func main() {
	w := &wrap{Tty: &tty.Plain{}}
	fmt.Println(cell.Run(w), w.n)
}
