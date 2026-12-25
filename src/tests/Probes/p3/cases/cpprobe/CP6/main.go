package main

import "fmt"

type node struct{ v int }

// Named pointer types whose names are the wrapper's own member names.
type Value *int
type ValueSlot *[]int
type Box *node
type FromBox *node

func viaInt[P ~*int](p P) int {
	*p += 2
	return *p + 1
}

func pslice[P ~*[]int](p P) int {
	*p = append(*p, 5)
	return len(*p) + (*p)[0]
}

func back[P ~*node](p P) *node { return (*node)(p) }

func wrap[P ~*node](q *node) P { return P(q) }

func rd[P ~*node](p P) int { return (*p).v }

func main() {
	i := 3
	fmt.Println(viaInt(Value(&i)), i)
	s := []int{1, 2}
	fmt.Println(pslice(ValueSlot(&s)), len(s))
	n := &node{v: 7}
	fmt.Println(back(Box(n)) == n, back(FromBox(n)) == n, rd(wrap[Box](n)), rd(wrap[FromBox](n)))
	var nb Box
	fmt.Println(back(nb) == nil, (*node)(wrap[FromBox](nil)) == nil)
}
