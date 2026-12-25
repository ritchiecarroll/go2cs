package main

import (
	"fmt"
	"sync"
)

type one[V any] struct {
	mu sync.Mutex
	v  V
}

type two[V any] struct {
	mu sync.Mutex
	v  V
}

func (o *one[V]) visit(f func([2]V)) {
	o.mu.Lock()
	defer o.mu.Unlock()
	f([2]V{o.v})
}

func (t *two[V]) visit(f func([2]V)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	f([2]V{1: t.v})
}

func main() {
	o, t := one[int]{v: 1}, two[int]{v: 2}
	p := func(a [2]int) { fmt.Println(a) }
	o.visit(p)
	t.visit(p)
}
