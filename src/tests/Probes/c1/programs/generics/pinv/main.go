package main

import "fmt"

type one struct{ v int }

type two struct{ m [2]one }

func (o *one) pin(f func(*int)) *int {
	f(&o.v)
	return &o.v
}

func (t *two) pin(f func(*int)) [2]*int {
	return [2]*int{t.m[0].pin(f), t.m[1].pin(f)}
}

func main() {
	var t two
	n := 0
	r := t.pin(func(p *int) { n++; *p = n })
	fmt.Println(*r[0], *r[1], len(r))
}
