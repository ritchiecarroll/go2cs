// Package itself: a pointer constraint that mentions its own parameter.
package itself

import "fmt"

type node struct {
	v    int
	next *node
}

func (n *node) Next() *node        { return n.next }
func (n *node) Val() int           { return n.v }
func (n *node) Link(m *node) *node { n.next = m; return n }
func (n *node) All() []*node       { return []*node{n, n.next} }
func (n *node) Each(f func(*node)) { f(n) }

func sum[T any, PT interface {
	*T
	Next() PT
	Val() int
}](p PT) int {
	s := 0
	for ; p != nil; p = p.Next() {
		s += p.Val()
	}
	return s
}

type Linked[T any, PT any] interface {
	*T
	Link(PT) PT
	All() []PT
	Each(func(PT))
}

func join[T any, PT Linked[T, PT]](a, b PT) (n int) {
	c := a.Link(b)
	c.Each(func(q PT) {
		if q == a {
			n = 100
		}
	})
	for _, q := range c.All() {
		if q == b || q == a {
			n++
		}
	}
	return n
}

func fresh[T any, PT Linked[T, PT]](n int) []PT {
	var out []PT
	for range n {
		p := PT(new(T))
		if len(out) > 0 {
			p.Link(out[len(out)-1])
		}
		out = append(out, p)
	}
	return out
}

type list[T any, PT interface {
	*T
	Next() PT
}] struct{ head PT }

func (l list[T, PT]) Len() (n int) {
	for p := l.head; p != nil; p = p.Next() {
		n++
	}
	return
}

// Run runs it.
func Run() {
	l := &node{1, &node{2, &node{3, nil}}}
	fmt.Println(sum(l), sum[node](l.next))
	fmt.Println(list[node, *node]{l}.Len())
	fmt.Println(join(l, &node{v: 7}), l.next.v)
	f := fresh[node](3)
	fmt.Println(len(f), f[2].next == f[1], f[2].next.next == f[0])
}
