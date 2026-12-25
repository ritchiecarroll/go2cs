// Func literals with a parameter called like a package, inside functions with such parameters.
package main

import (
	"fmt"

	"P35J/node"
	"P35J/source"
)

type local struct {
	n    int
	next *local
}

func outer(node *node.Node, p *local) string {
	f := func(node *local) int { node = node.next; return node.n }
	g := func(source *local) int { source = source.next; source.n++; return source.n }
	node = node.Next
	return fmt.Sprint(f(p), g(p), node.V)
}

func (node *local) both(source *local) int {
	node = node.next
	source = source.next.next
	return node.n*10 + source.n
}

func deep(source *source.Source) (out []int) {
	visit := func(fn func(node *local)) { fn(&local{7, &local{8, nil}}) }
	visit(func(node *local) {
		out = append(out, node.n)
		node = node.next
		out = append(out, node.n)
		source = source.Next
	})
	out = append(out, source.N)
	source = source.Next
	return append(out, source.N)
}

func swap(source, node *local) (int, int) {
	source, node = node, source
	source.n++
	return source.n, node.n
}

func loop(source *source.Source) (s string) {
	for i := 0; i < 2; i++ {
		defer func(source *local) { source = source.next; s += fmt.Sprint(source.n) }(&local{i, &local{i + 5, nil}})
		source = source.Next
	}
	return fmt.Sprint(source.N)
}

func main() {
	p := &local{1, &local{2, &local{3, nil}}}
	fmt.Println(1, outer(node.List("a", "b"), p), p.next.n)
	fmt.Println(2, p.both(p), deep(source.Chain(4, 5, 6)))
	a, b := swap(&local{1, nil}, &local{9, nil})
	fmt.Println(3, a, b, loop(source.Chain(1, 2, 3)))
}
