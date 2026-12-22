package main

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
)

type Comparer[T any] interface{ Compare(T) int }

type methodNode[E Comparer[E]] struct {
	value       E
	left, right *methodNode[E]
}

type MethodTree[E Comparer[E]] struct{ root *methodNode[E] }

func (n *methodNode[E]) insert(v E) *methodNode[E] {
	if n == nil {
		return &methodNode[E]{value: v}
	}
	switch c := v.Compare(n.value); {
	case c < 0:
		n.left = n.left.insert(v)
	case c > 0:
		n.right = n.right.insert(v)
	}
	return n
}

func (t *MethodTree[E]) Insert(v E) { t.root = t.root.insert(v) }

func (t *MethodTree[E]) All() iter.Seq[E] {
	return func(yield func(E) bool) { t.root.all(yield) }
}

func (n *methodNode[E]) all(yield func(E) bool) bool {
	return n == nil || (n.left.all(yield) && yield(n.value) && n.right.all(yield))
}

type OrderedSet[E interface {
	comparable
	Comparer[E]
}] struct {
	tree     MethodTree[E]
	elements map[E]bool
}

func (s *OrderedSet[E]) Has(e E) bool { return s.elements[e] }

func (s *OrderedSet[E]) Insert(e E) {
	if s.elements == nil {
		s.elements = make(map[E]bool)
	}
	if s.elements[e] {
		return
	}
	s.elements[e] = true
	s.tree.Insert(e)
}

func (s *OrderedSet[E]) All() iter.Seq[E] { return s.tree.All() }

type Set[E any] interface {
	Insert(E)
	Has(E) bool
	All() iter.Seq[E]
}

func InsertAll[E any](set Set[E], seq iter.Seq[E]) {
	for v := range seq {
		set.Insert(v)
	}
}

type when struct{ sec int }

func (t *when) Compare(u *when) int { return cmp.Compare(t.sec, u.sec) }

type money struct{ cents int }

func (m money) Compare(n money) int { return cmp.Compare(m.cents, n.cents) }

func trees() {
	var t MethodTree[*when]
	for _, s := range []int{3, 1, 2} {
		t.Insert(&when{s})
	}
	for w := range t.All() {
		w.sec *= 10
		fmt.Print(w.sec, " ")
	}
	fmt.Println(t.root.value.sec)
	var m MethodTree[money]
	m.Insert(money{5})
	m.Insert(money{4})
	fmt.Println(slices.Collect(m.All()))

	set := &OrderedSet[*when]{}
	a := &when{7}
	InsertAll[*when](set, slices.Values([]*when{a, {6}, a}))
	for w := range set.All() {
		fmt.Print(w.sec, " ")
	}
	fmt.Println(set.Has(a), set.Has(&when{7}))

}
