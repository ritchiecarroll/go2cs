package main

import "fmt"

// A pointer method called on a parenthesized addressable operand: Go takes the operand's address exactly as it does
// for the bare operand, `(r).get()` is `(&r).get()`.

type S struct{ n int }

func (s *S) Inc()    { s.n++ }
func (s S) Val() int { return s.n }

type C struct{ x S }

func (c *C) get() *S { return &c.x }
func (c *C) bump()   { c.x.n += 10 }
func (c C) val() int { return c.x.n }

var g C

// The receiver of a pointer method, parenthesized.
func (c *C) recv() {
	(c).get().Inc()
	((c)).bump()
}

// A value parameter, parenthesized.
func param(p C) int {
	(p).get().Inc()
	((p)).x.Inc()
	return p.x.n
}

// A value receiver, parenthesized.
func (c C) viaValue() int {
	(c).bump()
	return c.x.n
}

// A deferred pointer method through the parentheses takes the address when the defer runs its statement.
func deferred() (n int) {
	r := C{}
	defer func() { n = r.x.n }()
	defer (r).bump()
	(r).x.n = 1
	return
}

func main() {
	// G's witness: the pointer method's result dereferenced, then a pointer method on that.
	r := C{x: S{n: 1}}
	(*(r).get()).Inc()
	fmt.Println("paren", r.x.n)

	(r).get().Inc()
	((r)).get().Inc()
	(r).bump()
	fmt.Println("local", r.x.n)

	// Near misses: a parenthesized field, a field under parentheses, value methods.
	(r.x).Inc()
	(r).x.Inc()
	fmt.Println("value", (r).val(), (r.x).Val(), r.x.n)

	// A package variable.
	(g).get().Inc()
	(g).bump()
	fmt.Println("pkgvar", g.x.n)

	// A call result: a pointer result needs no address.
	(r.get()).Inc()
	fmt.Println("call", r.x.n)

	// A pointer: nothing to take.
	q := &r
	(q).get().Inc()
	q.recv()
	fmt.Println("pointer", r.x.n, param(r), r.viaValue(), r.x.n)

	// Elements.
	arr := [2]C{}
	(arr[1]).get().Inc()
	(arr[1]).bump()
	(arr)[1].bump()
	fmt.Println("array", arr[1].x.n)

	sl := []C{{}}
	(sl[0]).bump()
	fmt.Println("slice", sl[0].x.n)

	// A method value bound through the parentheses binds &r.
	f := (r).bump
	f()
	fmt.Println("methodvalue", r.x.n)

	fmt.Println("defer", deferred())

	var s S
	(s).Inc()
	fmt.Println("plain", s.n)
}
