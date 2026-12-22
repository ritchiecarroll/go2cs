package main

import "fmt"

type Lesser[T any] interface{ Less(T) bool }

type node struct{ n int }

func (a *node) Less(b *node) bool { return a.n < b.n }

type tree[T Lesser[T]] struct {
	root T
	kids []T
}

func (t *tree[T]) min(v T) T {
	if v.Less(t.root) {
		return v
	}
	return t.root
}

func (t *tree[T]) both() (T, T) { return t.root, t.root }

type pair[T Lesser[T]] struct{ a, b T }

func mk[T Lesser[T]](a, b T) pair[T] { return pair[T]{a, b} }

func storage() {
	a, b := &node{1}, &node{2}
	t := &tree[*node]{root: a, kids: []*node{a, b}}
	fmt.Println(t.min(b).n, t.root.n, t.kids[1].n)
	x := t.root
	x.n = 5
	y, z := t.both()
	y.n += z.n
	fmt.Println(a.n, x == a, t.root == a, t.min(b) != nil)
	for _, k := range t.kids {
		k.n++
		fmt.Println(k.n, k.Less(b))
	}
	p := mk(a, b)
	p.a.n = 7
	fmt.Println(a.n, p.b.n, *p.a)
	var q *node = p.a
	q.n++
	ks := t.kids
	ks[0] = b
	fmt.Println(q.n, t.kids[0].n, len(ks))
	fmt.Printf("%T %v\n", t.root, t.min(b) == b)
	w := *t.root
	w.n = 9
	fmt.Println(w, a.n, t.root.Less(b))
}
