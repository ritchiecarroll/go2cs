package main

import "fmt"

type one[V any] struct{ v V }

type two[V any] struct{ m [2]one[V] }

func (o *one[V]) pin(f func(*V)) *V {
	f(&o.v)
	return &o.v
}

func (t *two[V]) pin(f func(*V)) [2]*V {
	return [2]*V{t.m[0].pin(f), t.m[1].pin(f)}
}

func main() {
	var t two[int]
	n := 0
	r := t.pin(func(p *int) { n++; *p = n })
	fmt.Println(*r[0], *r[1], len(r))
}
