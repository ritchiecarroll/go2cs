package main

import (
	"fmt"

	"example.com/probe/lib"
)

type two interface {
	Name() string
	set(string) string
}
type im struct{ n string }

func (i *im) Name() string        { return i.n }
func (i *im) set(s string) string { i.n = s; return s }

type own struct{ two }

func g[X two](x X) string { return x.set("z") + x.Name() }

func main() {
	o := &own{&im{"a"}}
	fmt.Println(g(o), lib.F(o))
}
