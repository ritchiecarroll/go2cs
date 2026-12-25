package main

import (
	"fmt"

	"example.com/w1/lh"
	"example.com/w1/lx"
)

type both interface {
	Output(n int)
	Handle(s string) error
}

func main() {
	text := &lx.Text{}
	h := lh.Pipe(4)(text)
	fmt.Println(h.Handle("through the pipe"), text.N)
	fmt.Printf("%T\n", h)

	_, same := h.(*lh.Rotating[lx.HandlerOutputter])
	fmt.Println("one type in both packages", same)

	w, _ := lh.NewRotating[lx.Wide](text, 7)
	fmt.Println(w.Handle("wide"), w.Inner().Extra(), text.N)

	b, _ := lh.NewRotating[both](text, 9)
	fmt.Println(b.Handle("local interface"), text.N)

	p, _ := lh.NewRotating(text, 11)
	fmt.Println(p.Handle("pointer"), p.Inner() == text)

	defer func() { fmt.Println("recovered:", recover()) }()
	var none lx.HandlerOutputter
	lh.NewRotating(none, 1)
}
