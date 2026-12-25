// Pointer parameters, receivers and results called like a package the file imports, given new pointers.
package main

import (
	"fmt"

	"P35C/node"
	"P35C/source"
)

func walk(source *source.Source) (n int) {
	for source != nil {
		n += source.N
		source = source.Next
	}
	return
}

func both(source *source.Source, node *node.Node) string {
	s := ""
	for source != nil && node != nil {
		s += fmt.Sprint(source.N, node.V)
		source, node = source.Next, node.Next
	}
	return s
}

type local struct {
	n    int
	next *local
}

func (source *local) sum() (t int) {
	for source != nil {
		t += source.n
		source = source.next
	}
	return
}

func repoint(source, other *source.Source) int {
	source.N++
	source = other
	source.N += 100
	return source.N
}

func closure(source *source.Source) int {
	step := func() { source = source.Next }
	step()
	step()
	return source.N
}

func again(source *source.Source) int {
	if source.Next != nil {
		source := source.Next
		source = source.Next
		return source.N
	}
	return source.N
}

func mixed(node *node.Node, p *local) string {
	p = p.next
	node = node.Next
	p.n *= 2
	return fmt.Sprint(node.V, p.n)
}

func result(head *source.Source) (source *source.Source) {
	source = head
	source = source.Next
	return
}

func write(source *source.Source) {
	source.N = 50
	source = source.Next
	source.N = 60
	*source = *source.Next
}

func value(source source.Source) int {
	source.N += 1000
	return source.N
}

func main() {
	c := source.Chain(1, 2, 3)
	l := node.List("a", "b")
	fmt.Println(1, walk(c), both(c, l), c.N)
	lc := &local{1, &local{2, &local{3, nil}}}
	fmt.Println(2, lc.sum(), lc.n)
	a, b := source.Chain(5), source.Chain(7)
	fmt.Println(3, repoint(a, b), a.N, b.N, closure(c), again(c))
	fmt.Println(4, mixed(l, lc), lc.next.n, result(c).N)
	w := source.Chain(1, 2, 3)
	write(w)
	fmt.Println(5, w.N, w.Next.N, w.Next.Next == nil, value(*c), c.N)
}
