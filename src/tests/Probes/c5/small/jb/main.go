package main

import (
	"fmt"

	"example.com/jb/lib/embedded"
)

type Tracer interface {
	Start(name string) string
	End() error
}

type server struct {
	embedded.Unimplemented
	name string
}

type mine struct {
	embedded.Unimplemented
}

func (m *mine) Start(name string) string { return "mine " + name }

func run(t Tracer) { fmt.Println(t.Start("x"), t.End()) }

func main() {
	s := &server{name: "s"}
	run(s)
	run(&mine{})
	fmt.Println(s.Start("direct"), s.name)
	var v server
	fmt.Println(v.Start("addr"), v.End())
	f := s.Start
	fmt.Println(f("bound"))
	var t any = s
	_, ok := t.(Tracer)
	fmt.Println(ok)
}
