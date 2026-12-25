package lib

import (
	"fmt"
	"iter"
)

type narrow interface{ String() string }
type Named interface {
	fmt.Stringer
	comparable
}

type pile[S narrow] struct{ items []S }

func (p *pile[S]) push(s S) *pile[S] { p.items = append(p.items, s); return p }
func (p pile[S]) text() (r string) {
	for _, x := range p.items {
		r += x.String() + ";"
	}
	return
}

type Set[K Named] struct {
	pile[K]
	M map[K]*pile[K]
}

func NewSet[K Named](ks ...K) *Set[K] {
	s := &Set[K]{M: map[K]*pile[K]{}}
	for _, k := range ks {
		s.push(k)
		s.M[k] = (&pile[K]{}).push(k)
	}
	return s
}
func (s *Set[K]) Text() string { return s.text() }
func (s *Set[K]) All() iter.Seq2[int, K] {
	return func(yield func(int, K) bool) {
		for i, k := range s.items {
			if !yield(i, k) {
				return
			}
		}
	}
}

type Node[T fmt.Stringer] struct {
	V    T
	L, R *Node[T]
}
type NodeOf[T Named] = *Node[T]

func (n *Node[T]) Insert(v T) *Node[T] {
	if n == nil {
		return &Node[T]{V: v}
	}
	if v.String() < n.V.String() {
		n.L = n.L.Insert(v)
	} else {
		n.R = n.R.Insert(v)
	}
	return n
}
func (n *Node[T]) Walk(f func(T)) {
	if n != nil {
		n.L.Walk(f)
		f(n.V)
		n.R.Walk(f)
	}
}
func Tree[T Named](vs ...T) NodeOf[T] {
	var n *Node[T]
	for _, v := range vs {
		n = n.Insert(v)
	}
	return n
}
