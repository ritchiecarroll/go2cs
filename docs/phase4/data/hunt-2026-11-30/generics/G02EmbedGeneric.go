package main

import "fmt"

type Box[T any] struct{ V T }

func (b Box[T]) Get() T     { return b.V }
func (b *Box[T]) Set(v T)   { b.V = v }

type Pair[K comparable, V any] struct {
	Box[V]
	Key K
}

type Named[T any] struct {
	*Box[T]
	Name string
}

func main() {
	p := Pair[string, int]{Box[int]{3}, "k"}
	p.Set(5)
	fmt.Println(p.Get(), p.V, p.Key)
	fmt.Printf("%v %+v\n", p, p)
	n := Named[float64]{&Box[float64]{1.5}, "n"}
	n.Set(2.5)
	fmt.Println(n.Get(), n.V, n.Name)
	var i interface{ Get() int } = p
	fmt.Println(i.Get())
	var j interface{ Set(float64) } = n
	j.Set(9)
	fmt.Println(n.V)
	q := p
	q.Set(7)
	fmt.Println(p.V, q.V)
}
