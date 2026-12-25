package main

import "fmt"

type plain struct{ V int }

func (h plain) Get() int     { return h.V }
func (h plain) Name() string { return "plain" }

type hold[E any] struct{ V E }

func (h hold[E]) Get() E       { return h.V }
func (h hold[E]) Name() string { return "hold" }

type valued[E any] interface {
	~struct{ V E }
	Get() E
}
type named interface {
	~struct{ V int }
	Get() int
	Name() string
}

func show[E any, H valued[E]](h H) string { return fmt.Sprintf("%T %v", h, h) }
func viaNamed[H named](h H) string        { return show[int](h) }
func nameOf[H named](h H) string          { return h.Name() + show[int](h) }

func main() {
	fmt.Println(viaNamed(hold[int]{3}), nameOf(hold[int]{4}))
	fmt.Println(show[int](hold[int]{5}), show[int](plain{6}))
}
