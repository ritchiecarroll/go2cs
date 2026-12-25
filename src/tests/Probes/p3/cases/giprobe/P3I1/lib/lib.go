// Package lib holds generic interfaces over method constraints in shapes the seat's own row does not carry.
package lib

import "fmt"

type Object interface{ Name() string }

// Pair has two constrained parameters; its implementations declare them in the other order.
type Pair[K fmt.Stringer, V Object] interface {
	Put(k K, v V)
	Dump() []string
}

type pairs[V Object, K fmt.Stringer] struct {
	keys []K
	vals []V
}

func (p *pairs[V, K]) Put(k K, v V) {
	p.keys = append(p.keys, k)
	p.vals = append(p.vals, v)
}

func (p *pairs[V, K]) Dump() (out []string) {
	for i, k := range p.keys {
		out = append(out, k.String()+"="+p.vals[i].Name())
	}
	return out
}

func NewPairs[K fmt.Stringer, V Object]() Pair[K, V] { return &pairs[V, K]{} }

type one[V Object, K fmt.Stringer] struct {
	k K
	v V
	n *int
}

func (o one[V, K]) Put(k K, v V) { *o.n++ }
func (o one[V, K]) Dump() []string {
	return []string{o.k.String() + ":" + o.v.Name(), fmt.Sprint(*o.n)}
}

func NewOne[K fmt.Stringer, V Object](k K, v V) Pair[K, V] {
	n := 0
	return one[V, K]{k, v, &n}
}

type Setter[T any] interface {
	*T
	Set(s string)
	Get() string
}

// Triple has the erased P between two kept parameters.
type Triple[X Object, T any, P Setter[T]] interface {
	Fill(x X) P
	Last() X
}

type triple[T any, P Setter[T], X Object] struct {
	last X
	n    int
}

func (t *triple[T, P, X]) Fill(x X) P {
	t.last = x
	t.n++
	p := P(new(T))
	p.Set(x.Name() + fmt.Sprint(t.n))
	return p
}

func (t *triple[T, P, X]) Last() X { return t.last }

func NewTriple[X Object, T any, P Setter[T]]() Triple[X, T, P] { return &triple[T, P, X]{} }

type Informer[T Object] struct{ names []string }

func (i *Informer[T]) Add(o T)         { i.names = append(i.names, o.Name()) }
func (i *Informer[T]) Names() []string { return i.names }

// Factory names a witnessed generic struct in a method.
type Factory[T Object] interface{ Informer() *Informer[T] }

type shared[T Object] struct{ inf *Informer[T] }

func (s *shared[T]) Informer() *Informer[T] {
	if s.inf == nil {
		s.inf = &Informer[T]{}
	}
	return s.inf
}

func NewFactory[T Object]() Factory[T] { return &shared[T]{} }

func Feed[T Object](f Factory[T], items ...T) []string {
	for _, o := range items {
		f.Informer().Add(o)
	}
	return f.Informer().Names()
}

type Inner[T Object] interface{ In(o T) string }

type Outer[T Object] interface {
	Inner[T]
	Out() T
}

type Box[T Object] struct{ Os []Outer[T] }

func (b Box[T]) All() (out []string) {
	for _, o := range b.Os {
		out = append(out, o.In(o.Out()))
	}
	return out
}

type Callback[T Object] func(in Inner[T], o T) string

func Run[T Object](cb Callback[T], in Inner[T], o T) string { return cb(in, o) }

func Pipe[T Object](in Inner[T], items ...T) <-chan string {
	ch := make(chan string, len(items))
	for _, o := range items {
		ch <- in.In(o)
	}
	close(ch)
	return ch
}

func Kind[T Object](v any) string {
	switch x := v.(type) {
	case Outer[T]:
		return "outer " + x.Out().Name()
	case Inner[T]:
		return "inner"
	}
	return "neither"
}

// Wrapped embeds the generic interface in a struct.
type Wrapped[T Object] struct {
	Inner[T]
	Tag string
}

func (w Wrapped[T]) Both(o T) string { return w.Tag + w.In(o) }
