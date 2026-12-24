package main

import (
	"fmt"

	"WitnessTypeOwnConstraint/api"
	"WitnessTypeOwnConstraint/rotate"
)

// both has the constraint's methods and embeds neither interface.
type both interface {
	Output(n int)
	Handle(s string) error
}

func inPlace() {
	fmt.Println("== in place")
	text := &api.Text{}
	h := rotate.Pipe(4)(text)
	fmt.Println(h.Handle("through the pipe"), text.N)
	fmt.Printf("%T\n", h)

	_, same := h.(*rotate.Rotating[api.HandlerOutputter])
	fmt.Println("one type in both packages", same)

	w, _ := rotate.NewRotating[api.Wide](text, 7)
	fmt.Println(w.Handle("wide"), w.Inner().Extra(), text.N)

	b, _ := rotate.NewRotating[both](text, 9)
	fmt.Println(b.Handle("local interface"), text.N)

	p, _ := rotate.NewRotating(text, 11)
	fmt.Println(p.Handle("pointer"), p.Inner() == text)

	defer func() { fmt.Println("recovered:", recover()) }()
	var none api.HandlerOutputter
	rotate.NewRotating(none, 1)
}
