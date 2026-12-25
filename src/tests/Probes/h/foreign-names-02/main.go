package main

import (
	"fmt"

	"example.com/alias2/cell"
)

type own struct{ n int }

func (o *own) Start() error { o.n++; return nil }
func (o *own) Stop() error  { return nil }

var _ cell.Tty = &own{}

func main() {
	o := &own{}
	var t cell.Tty = o
	fmt.Println(cell.Run(o), t.Stop(), o.n)
}
