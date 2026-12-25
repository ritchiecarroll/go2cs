package main

import (
	"fmt"

	"example.com/probe/lib"
)

type less[T any] interface {
	Less(T) bool
	lib.I
}
type own struct {
	lib.I
	n int
}

func (o *own) Less(p *own) bool { return o.n < p.n }

func g[X less[X]](x, y X) (bool, string) { return x.Less(y), x.Name() }

func main() {
	o := &own{lib.New("a"), 1}
	fmt.Println(fmt.Sprint(g(o, &own{o, 2})))
}
