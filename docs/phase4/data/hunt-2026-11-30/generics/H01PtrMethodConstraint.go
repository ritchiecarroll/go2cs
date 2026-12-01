package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Init()        { c.n = 10 }
func (c *Counter) Inc()         { c.n++ }
func (c Counter) String() string { return fmt.Sprintf("C%d", c.n) }

type Initer[T any] interface {
	*T
	Init()
}

func New[T any, PT Initer[T]]() T {
	var t T
	PT(&t).Init()
	return t
}

func NewPtr[T any, PT interface {
	*T
	Init()
	Inc()
}]() PT {
	p := PT(new(T))
	p.Init()
	p.Inc()
	return p
}

func main() {
	c := New[Counter]()
	fmt.Println(c, c.n)
	p := NewPtr[Counter]()
	fmt.Println(p.n, *p, p.String())
	fmt.Printf("%T %T\n", c, p)
}
