package main

import "fmt"

type Counter func() int

func (c *Counter) Wrap(add int) {
	old := *c
	*c = func() int { return old() + add }
}

type T struct{ v int }

func (t *T) Inc() { t.v++ }

type holder struct{ pc *Counter }

func one() int { return 1 }

func viaParam(p *Counter) {
	(*p).Wrap(1)
	p.Wrap(1)
}

func main() {
	var d Counter = one
	p := &d
	(*p).Wrap(1)
	p.Wrap(1)
	pp := &p
	(*pp).Wrap(1)
	(**pp).Wrap(1)
	fmt.Println("deref", d())
	viaParam(&d)
	h := holder{pc: &d}
	h.pc.Wrap(1)
	(*h.pc).Wrap(1)
	fmt.Println("param, field", d())
	t := &T{}
	(*t).Inc()
	tp := &t
	(**tp).Inc()
	(*tp).Inc()
	fmt.Println("struct", t.v)
}
