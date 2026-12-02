package main

import "fmt"

// Rows that need three converter rules together: a deferred pointer-method call boxes its variable, a type-switch
// clause variable of a reference kind takes a heap binding, and a closure shares a variable written at any depth
// or in a loop iteration. Each row prints a wrong value, or fails to compile, with any one rule alone.

type List []int

func (l *List) Push(k int) { *l = append(*l, k) }

type Mid struct{ in Inner }

type Deep struct{ mid Mid }

func clauseSlice(x any) {
	switch v := x.(type) {
	case List:
		defer func() { fmt.Println("clause slice end", len(v), v) }()
		defer v.Push(1)
	}
}

func deepResult() (v Deep) {
	defer func() { fmt.Println("deep result end", v.mid.in.hits) }()
	defer v.mid.in.Add(7)
	return
}

func loopLocal() {
	for c, i := Count(1), 0; i < 2; i++ {
		defer func() { fmt.Println("loop local end", int(c)) }()
		defer c.Inc()
	}
}

func unionRows() {
	clauseSlice(List{1})
	fmt.Println("deep result", deepResult().mid.in.hits)
	loopLocal()
}
