package main

import "fmt"

type A interface {
	Name() string
	marked(n int) string
}
type C interface {
	Name() string
	marked(n int) string
}
type V struct{}

func (V) Name() string        { return "v" }
func (V) marked(n int) string { return fmt.Sprint("s", n) }

type L struct{ A }

func main() {
	l := &L{V{}}
	var c C = l
	fmt.Println(c.Name(), c.marked(1))
}
