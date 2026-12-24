package main

import "fmt"

// Counter is a named func type with a pointer method: the method rewrites the func the variable holds.
type Counter func() int

func (c *Counter) Wrap(add int) {
	old := *c
	*c = func() int { return old() + add }
}

func (c Counter) Value() int { return c() }

// Kind and Blank do not use the receiver, and do not name it.
func (*Counter) Kind() string { return "counter" }

func (_ *Counter) Blank(n int) int { return n }

// Or answers for a nil func as well.
func (c Counter) Or(n int) int {
	if c == nil {
		return n
	}
	return c()
}

type wrapper interface {
	Wrap(int)
	Kind() string
	Blank(int) int
	Or(int) int
}

// Step is generic, with a receiver that has no name.
type Step[E any] func(E) E

func (*Step[E]) Zero() (e E) { return }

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

	var zero Counter
	fmt.Println("no name:", zero.Kind(), zero.Blank(3), (*Counter)(nil).Kind(), new(Step[string]).Zero() == "")
	w := any(&zero).(wrapper)
	fmt.Println("nil func behind an interface:", w.Or(8), w.Kind(), w.Blank(4))
	zero = one
	w.Wrap(6)
	fmt.Println("func behind an interface:", w.Or(8), zero())
	var direct wrapper = new(Counter)
	fmt.Println("nil func of new:", direct.Or(9))

	// A method expression through a pointer calls a value method on the func the pointer holds, also when that is nil.
	var none Counter
	or := (*Counter).Or
	fmt.Println("method expressions of a nil func:", Counter.Or(none, 10), (*Counter).Or(&none, 11), or(&none, 12), or(&c, 13))
	func() {
		defer func() { fmt.Println("of a nil pointer:", recover()) }()
		or(nil, 14)
	}()

	inc := func() { c.Wrap(1) }
	inc()
	inc()
	fmt.Println("closure:", c())

	defer func() { fmt.Println("deferred read:", c()) }()
	defer c.Wrap(7)
}
