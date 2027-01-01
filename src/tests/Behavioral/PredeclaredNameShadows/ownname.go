package main

import (
	"fmt"
	"strings"
)

// A type parameter with the name of the type that declares it hides the type inside the declaration, and in a method
// whose receiver names it so (issue 194).

type Vec[Vec ~[]E, E any] interface {
	~[]E
	Size() int
	Same(Vec) bool
}

type Box[Box any] struct {
	v    Box
	more []Box
	by   map[string]*Box
}

func (b Box[T]) Get() T { return b.v }

func (b *Box[Box]) Set(v Box, more ...Box) *Box {
	var last Box = b.v
	b.v = v
	b.more = append(b.more, more...)
	b.by = map[string]*Box{"last": &last}
	keep := func(Box int) int { return Box + len(b.more) }
	if keep(1) > 100 {
		return new(Box)
	}
	return &last
}

func (b Box[Box]) Zero() (zero Box) { return }

type Chain[Chain any, Next any] struct {
	Head Chain
	Tail *Next
}

func (c Chain[Next, Chain]) Swap() (Chain, Next) { return *c.Tail, c.Head }

func (c *Chain[Chain, _]) SetHead(v Chain) { c.Head = v }

type Map[Map comparable] map[Map][]Map

func (m Map[Map]) Add(k Map) { m[k] = append(m[k], k) }

type Fn[Fn any] func(Fn) Fn

func (f Fn[Fn]) Twice(v Fn) Fn { return f(f(v)) }

type Own[Own fmt.Stringer] struct{ Inner Own }

func (o Own[Own]) String() string { return "<" + o.Inner.String() + ">" }

type ints []int

func (x ints) Size() int        { return len(x) }
func (x ints) Same(y ints) bool { return len(x) == len(y) }

func size[V Vec[V, E], E any](v V) (int, bool) { return v.Size(), v.Same(v[:1]) }

func Same[Same any](x Same) Same { return x }

type text string

func (t text) String() string { return strings.ToUpper(string(t)) }

func ownNames() {
	b := Box[int]{v: 3}
	fmt.Println(*b.Set(4, 5, 6), b.Get(), b.more, *b.by["last"], b.Zero(), Box[string]{v: "s"}.Get())
	n := "tail"
	c := Chain[int, string]{1, &n}
	c.SetHead(2)
	fmt.Println(c.Swap())
	m := Map[string]{}
	m.Add("k")
	m.Add("k")
	fmt.Println(m, Fn[int](func(x int) int { return x * 3 }).Twice(2))
	fmt.Println(Own[Own[text]]{Own[text]{"in"}}, Same("s"))
	fmt.Println(size(ints{1, 2}))
	fmt.Printf("%T %T %+v\n", b, c, Box[Box[int]]{v: Box[int]{v: 7}})
}
