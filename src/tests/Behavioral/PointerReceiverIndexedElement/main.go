// PointerReceiverIndexedElement: a pointer receiver of a named slice, array or map type, dereferenced in
// parentheses and indexed (`(*(r))[i].Inc()`; `(r)[i].Inc()` on an array), and a pointer method called on
// an element of a pointer receiver of a named array type (`r[i].get()`). The write must land in the caller's
// value.
package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Sl []S

func (r *Sl) parenDeref() {
	(*(r))[1].Inc()
	p := &(*(r))[0]
	p.n += 10
}

type Arr [2]S

func (r *Arr) parenDeref() {
	(*(r))[1].Inc()
	((*r))[0].Inc()
}

// The receiver parenthesized but not dereferenced: Go indexes through the pointer.
func (r *Arr) parenIdent() {
	(r)[1].Inc()
	f := (r)[0].Inc
	f()
}

type Ms map[string]*S

func (r *Ms) parenDeref() { (*(r))["a"].Inc() }

type C struct{ x S }

func (c *C) get() *S { return &c.x }

func (c *C) bump() { c.x.n += 100 }

type Cs [2]C

func (r *Cs) indexCall() {
	(*r[1].get()).Inc()
	r[0].bump()
	f := r[1].bump
	f()
}

func main() {
	s := Sl{{n: 1}, {n: 1}}
	s.parenDeref()
	fmt.Println("slice", s[0].n, s[1].n)

	a := Arr{{n: 1}, {n: 1}}
	a.parenDeref()
	fmt.Println("array", a[0].n, a[1].n)
	a.parenIdent()
	fmt.Println("array paren", a[0].n, a[1].n)

	m := Ms{"a": {n: 1}}
	m.parenDeref()
	fmt.Println("map", m["a"].n)

	c := Cs{{x: S{n: 1}}, {x: S{n: 1}}}
	c.indexCall()
	fmt.Println("index-call", c[0].x.n, c[1].x.n)
}
