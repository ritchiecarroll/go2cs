// Package written: a method with the name of its struct, called from another package.
package written

import (
	"fmt"

	"BoundPastHiddenEmbed/written/lib"
)

type W interface{ Write(string) string }
type own struct{ lib.Write }

// Run runs it.
func Run() {
	w := lib.New()
	fmt.Println(w.Write("a"))
	var i W = w
	fmt.Println(i.Write("b"))
	o := own{w}
	fmt.Println(o.Write.Write("c"))
	f := w.Write
	fmt.Println(f("d"), lib.Write.Write(w, "e"))
	var r lib.Read
	fmt.Println(r.Read(), r.Read(), r.Peek())
	var ri interface{ Read() int } = &r
	fmt.Println(ri.Read())
	p := lib.NewPeek()
	fmt.Println(p.Peek(), p.Read(), p.Peek())
	var pi interface{ Peek() int } = p
	fmt.Println(pi.Peek())
	w = lib.Write{}
	defer func() { fmt.Println(recover() != nil) }()
	w.Write("x")
}
