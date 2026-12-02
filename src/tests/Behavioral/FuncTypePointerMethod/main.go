package main

import "fmt"

// Counter is a named func type with a pointer method: the method rewrites the func the variable holds.
type Counter func() int

func (c *Counter) Wrap(add int) {
	old := *c
	*c = func() int { return old() + add }
}

func (c Counter) Value() int { return c() }

type holder struct {
	name string
	c    Counter
}

func one() int { return 1 }

func viaParam(c Counter) int {
	c.Wrap(10)
	return c()
}

func viaResult() (c Counter) {
	c = one
	c.Wrap(20)
	return
}

func viaPointer(p *Counter) {
	p.Wrap(30)
}

// viaDeref spells the receiver as an explicit dereference: Go takes `&(*p)`, which is p.
func viaDeref(p *Counter) {
	(*p).Wrap(2)
	(*(p)).Wrap(3)
}

func main() {
	var c Counter = one
	c.Wrap(100)
	fmt.Println("local:", c(), c.Value())

	wrap := c.Wrap
	wrap(1000)
	fmt.Println("method value:", c())

	viaPointer(&c)
	fmt.Println("through a pointer:", c())

	viaDeref(&c)
	pc := &c
	(*pc).Wrap(4)
	fmt.Println("through a dereference:", c())

	fmt.Println("parameter:", viaParam(one), "caller's unchanged:", c())
	fmt.Println("named result:", viaResult()())

	h := holder{name: "h", c: one}
	h.c.Wrap(5)
	fmt.Println("field:", h.name, h.c())

	inc := func() { c.Wrap(1) }
	inc()
	inc()
	fmt.Println("closure:", c())

	defer func() { fmt.Println("deferred read:", c()) }()
	defer c.Wrap(7)
}
