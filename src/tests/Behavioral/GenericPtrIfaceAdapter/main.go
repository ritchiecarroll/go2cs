package main

import "fmt"

// A generic type whose methods have POINTER receivers implements a generic interface at a type argument. Each
// instantiation needs a pointer adapter whose interface is the generic interface over the type's OWN parameters,
// so one adapter class serves every instantiation.

type Node struct {
	Kind int
	Pos  int
}

type Source[T any] interface {
	Next() (T, bool)
	Reset()
}

type sliceSource[T any] struct {
	s []T
	i int
}

func (s *sliceSource[T]) Next() (T, bool) {
	var zero T
	if s.i >= len(s.s) {
		return zero, false
	}
	v := s.s[s.i]
	s.i++
	return v, true
}

func (s *sliceSource[T]) Reset() { s.i = 0 }

// The same shape under a second name, used at ONE type argument only.
type ringSource[T any] struct {
	s []T
	i int
}

func (r *ringSource[T]) Next() (T, bool) {
	var zero T
	if r.i >= len(r.s) {
		return zero, false
	}
	v := r.s[r.i]
	r.i++
	return v, true
}

func (r *ringSource[T]) Reset() { r.i = 0 }

// Control: a plain type implementing the generic interface at *Node.
type nodeOnce struct {
	n    *Node
	done bool
}

func (o *nodeOnce) Next() (*Node, bool) {
	if o.done {
		return nil, false
	}
	o.done = true
	return o.n, true
}

func (o *nodeOnce) Reset() { o.done = false }

// The struct's own type parameter appears inside the interface's argument: Source[[]T].
type chunker[T any] struct {
	s    []T
	size int
	i    int
}

func (c *chunker[T]) Next() ([]T, bool) {
	if c.i >= len(c.s) {
		return nil, false
	}
	end := min(c.i+c.size, len(c.s))
	v := c.s[c.i:end]
	c.i = end
	return v, true
}

func (c *chunker[T]) Reset() { c.i = 0 }

// Embedded interface over the struct's own type parameters: gxa supplies Reset and promotes Next, gxb the reverse.
type gxa[T any] struct{ Source[T] }

func (g *gxa[T]) Reset() { fmt.Println("gxa reset") }

type gxb[T any] struct{ Source[T] }

func (g *gxb[T]) Next() (T, bool) {
	v, ok := g.Source.Next()
	return v, ok
}

// Two parameters at equal arguments: at pair[int, int] the argument int stands for V, the parameter Next returns, not K.
type pair[K comparable, V any] struct {
	k K
	v []V
	i int
}

func (p *pair[K, V]) Next() (V, bool) {
	var zero V
	if p.i >= len(p.v) {
		return zero, false
	}
	x := p.v[p.i]
	p.i++
	return x, true
}

func (p *pair[K, V]) Reset() { p.i = 0 }

func drain[T any](name string, src Source[T]) {
	src.Reset()
	n := 0
	for {
		v, ok := src.Next()
		if !ok {
			break
		}
		fmt.Printf("%s %d: %v\n", name, n, v)
		n++
	}
}

func main() {
	nodes := []*Node{{Kind: 1, Pos: 10}, {Kind: 2, Pos: 20}}

	var a Source[*Node] = &sliceSource[*Node]{s: nodes}
	var b Source[int] = &sliceSource[int]{s: []int{7, 8, 9}}
	var c Source[string] = &ringSource[string]{s: []string{"x", "y"}}
	var d Source[*Node] = &nodeOnce{n: nodes[1]}
	var e Source[[]int] = &chunker[int]{s: []int{1, 2, 3, 4, 5}, size: 2}

	drain("nodes", a)
	drain("ints", b)
	drain("ring", c)
	drain("once", d)
	drain("chunks", e)

	drain("gxa", Source[int](&gxa[int]{Source: &sliceSource[int]{s: []int{4, 5}}}))
	drain("gxb", Source[string](&gxb[string]{Source: &ringSource[string]{s: []string{"p"}}}))

	drain("pair int", Source[int](&pair[int, int]{k: 1, v: []int{3, 4}}))
	drain("pair string", Source[string](&pair[int, string]{k: 2, v: []string{"y"}}))

	// The generic function instantiated over the pointer type, called through the adapter twice.
	drain("again", a)
	fmt.Println(a.Next())
}
