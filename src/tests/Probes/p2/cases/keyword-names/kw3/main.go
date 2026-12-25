package main

import "fmt"

type A interface {
	Name() string
	sealed(n int) string
}
type C interface {
	Name() string
	sealed(n int) string
}
type V struct{}

func (V) Name() string        { return "v" }
func (V) sealed(n int) string { return fmt.Sprint("s", n) }

type L struct{ A }

func main() {
	l := &L{V{}}
	var a any = l
	c := a.(C)
	fmt.Println(c.Name(), c.sealed(1))
}
