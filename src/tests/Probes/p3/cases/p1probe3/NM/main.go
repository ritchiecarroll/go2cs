package main

import "fmt"

type node struct{ v int }

func (n *node) Bump() { n.v++ }

type Bumper interface{ Bump() }

// An exact pointer term beside a method, inline and through a named interface.
func inlineM[T interface {
	*node
	Bump()
}](p T) bool {
	return p == nil
}

func namedM[T interface {
	*node
	Bumper
}](p T) bool {
	if p != nil {
		p.Bump()
	}
	return p == nil
}

// The pointer-method pattern: PT's term is a pointer to another type parameter.
func make2[T any, PT interface {
	*T
	Bump()
}](p PT) bool {
	return p == nil
}

func main() {
	n := &node{v: 1}
	fmt.Println(inlineM(n), inlineM[*node](nil), namedM(n), namedM[*node](nil), n.v)
	fmt.Println(make2[node](n), make2[node](nil))
}
