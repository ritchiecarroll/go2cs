package main

import "fmt"

type box[T any] struct{ v T }

func (b box[T]) get() T   { return b.v }
func (b *box[T]) set(v T) { b.v = v }

type outer struct{ box[map[string]int] }
type ptrOuter struct {
	*box[map[string]int]
	n int
}
type gen[T any] struct{ box[T] }

func main() {
	o := outer{box[map[string]int]{map[string]int{"a": 1}}}
	fmt.Println(outer.get(o), (*outer).get(&o))
	(*outer).set(&o, map[string]int{"b": 2})
	fmt.Println(o.get(), box[map[string]int].get(o.box))
	p := ptrOuter{&o.box, 1}
	ptrOuter.set(p, nil)
	fmt.Println(ptrOuter.get(p) == nil, o.get() == nil)
	g := gen[map[string]int]{o.box}
	gen[map[string]int].get(g)
	(*gen[map[string]int]).set(&g, map[string]int{"c": 3})
	f := g.get
	fmt.Println(f(), len(gen[map[string]int].get(g)))
}
