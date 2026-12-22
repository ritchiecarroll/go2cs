// A bare return, and a return under defer, hand the caller a copy of a named result. The function can have kept the
// variable itself: a pointer to it, a slice of it, a function over it. In Go the caller's array and that variable are two.
package main

import "fmt"

type pair [2]int

type box struct {
	name string
	a    [2]int
}

type outer struct{ in box }

var keptPair *pair

func (p *pair) keep()      { keptPair = p }
func (p *pair) first() int { return p[0] }

var keptArray *[2]int

// The address, a slice, an element's address and a function over the result all leave with it.
func address(t [2]int) (r [2]int, p *[2]int) { r = t; p = &r; return }

func sliced(t [2]int) (r [2]int, s []int) { r = t; s = r[:]; return }

func element(t [2]int) (r [2]int, e *int) { r = t; e = &r[0]; return }

func closure(t [2]int) (r [2]int, set func(int)) {
	r = t
	set = func(v int) { r[0] = v }
	return
}

func reader(t [2]int) (r [2]int, get func() int) {
	r = t
	get = func() int { return r[0] }
	return
}

// One result, its address kept in a package variable.
func global(t [2]int) (r [2]int) {
	r = t
	keptArray = &r
	return
}

// A defined array type, whose pointer method keeps its receiver, and a method value over it.
func method(t pair) (r pair) {
	r = t
	r.keep()
	return
}

func methodValue(t pair) (r pair, f func() int) {
	r = t
	f = r.first
	return
}

// A struct that holds an array, by its own address, by the field's and by a slice of the field.
func structAddress(t [2]int) (r box, p *box) { r.a = t; p = &r; return }

func fieldAddress(t [2]int) (r box, p *[2]int) { r.a = t; p = &r.a; return }

func fieldSlice(t [2]int) (r outer, s []int) { r.in.a = t; s = r.in.a[:]; return }

// An array of arrays.
func nested(t [2]int) (r [2][2]int, p *[2]int) { r[1] = t; p = &r[1]; return }

// Under defer the result is read after the deferred calls, for a bare return and for one with a value.
func deferred(t [2]int) (r [2]int, p *[2]int) {
	defer func() { r[1]++ }()
	r = t
	p = &r
	return
}

func deferredValue(t [2]int) (r [2]int) {
	defer func() { r[1]++ }()
	keptArray = &r
	return t
}

func deferredNames(t [2]int) (r [2]int, s []int) {
	defer func() { r[1]++ }()
	r = t
	s = r[:]
	return r, s
}

func recovered(t [2]int) (r [2]int, p *[2]int) {
	defer func() { recover() }()
	r = t
	p = &r
	panic("stop")
}

// A type parameter's array.
func generic[T ~[2]int](t T) (r T, p *T) { r = t; p = &r; return }

func genericClosure[T any](t T) (r T, set func(T)) {
	r = t
	set = func(v T) { r = v }
	return
}

func genericDeferred[T any](t T) (r T, p *T) {
	defer func() {}()
	r = t
	p = &r
	return
}

func genericSliced[T ~[2]int](t T) (r T, s []int) { r = t; s = r[:]; return }

// With its values written, the return copies the sliced parameter too.
func genericExplicit[T ~[2]int](t T) (T, []int) {
	s := t[:]
	return t, s
}

// The deferred function hands the slice out.
func deferredSlice(t [2]int) (r [2]int, s []int) {
	defer func() { s = r[:] }()
	r = t
	return
}

// A return from inside a range over a function.
func ranged(t [2]int) (r [2]int, p *[2]int) {
	for v := range func(yield func([2]int) bool) { yield(t) } {
		r = v
		p = &r
		return
	}
	return
}

// Nothing keeps these results, so their returns read as before: copy finishes with the slice it is given, and a function
// called where it is written, or by defer, is over before the caller has the value.
func filled(b []int) (r [2]int) {
	copy(r[:], b)
	func() { r[1]++ }()
	return
}

func plain(t [2]int) (r [2]int, ok bool) {
	r = t
	r[1]++
	ok = r[0] > 0
	return
}

func plainDeferred(t [2]int) (r [2]int, err error) {
	defer func() { err = nil }()
	r = t
	return
}

func main() {
	t := [2]int{1, 2}

	// Each call binds new variables: an assignment to an existing array copies into it.
	{
		r, p := address(t)
		p[0] = 9
		fmt.Println("address", r, *p)
	}

	{
		r, s := sliced(t)
		s[0] = 9
		fmt.Println("sliced", r, s)
	}

	{
		r, e := element(t)
		*e = 9
		fmt.Println("element", r, *e)
	}

	{
		r, set := closure(t)
		set(9)
		fmt.Println("closure", r)
	}

	{
		r, get := reader(t)
		r[0] = 9
		fmt.Println("reader", r, get())
	}

	{
		r := global(t)
		r[0] = 9
		fmt.Println("global", r, *keptArray)
	}

	{
		d := method(pair{1, 2})
		d[0] = 9
		fmt.Println("method", d, *keptPair)
	}

	{
		d, f := methodValue(pair{1, 2})
		d[0] = 9
		fmt.Println("method value", d, f())
	}

	{
		b, bp := structAddress(t)
		b.a[0] = 9
		fmt.Println("struct", b.a, bp.a)
	}

	{
		b, p := fieldAddress(t)
		p[0] = 9
		fmt.Println("field", b.a, *p)
	}

	{
		o, s := fieldSlice(t)
		s[0] = 9
		fmt.Println("field slice", o.in.a, s)
	}

	{
		n, p := nested(t)
		p[0] = 9
		fmt.Println("nested", n, *p)
	}

	{
		r, p := deferred(t)
		p[0] = 9
		fmt.Println("deferred", r, *p)
	}

	{
		r := deferredValue(t)
		r[0] = 9
		fmt.Println("deferred value", r, *keptArray)
	}

	{
		r, s := deferredNames(t)
		s[0] = 9
		fmt.Println("deferred names", r, s)
	}

	{
		r, p := recovered(t)
		p[0] = 9
		fmt.Println("recovered", r, *p)
	}

	{
		r, p := generic(t)
		p[0] = 9
		fmt.Println("generic", r, *p)
	}

	{
		r, setT := genericClosure(t)
		r[0] = 9
		r2, setT2 := genericClosure(r)
		setT(t)
		setT2(t)
		fmt.Println("generic closure", r, r2)
	}

	{
		r, p := genericDeferred(t)
		p[0] = 9
		fmt.Println("generic deferred", r, *p)
	}

	{
		r, s := genericSliced(t)
		s[0] = 9
		fmt.Println("generic sliced", r, s)
	}

	{
		r, s := genericExplicit(t)
		s[0] = 9
		fmt.Println("generic explicit", r, s)
	}

	{
		r, s := deferredSlice(t)
		s[0] = 9
		fmt.Println("deferred slice", r, s)
	}

	{
		r, p := ranged(t)
		p[0] = 9
		fmt.Println("ranged", r, *p)
	}

	{
		lit := func(t [2]int) (r [2]int, p *[2]int) {
			r = t
			p = &r
			return
		}
		r, p := lit(t)
		p[0] = 9
		fmt.Println("literal", r, *p)
	}

	{
		litDeferred := func(t [2]int) (r [2]int, p *[2]int) {
			defer func() { r[1]++ }()
			r = t
			p = &r
			return
		}
		r, p := litDeferred(t)
		p[0] = 9
		fmt.Println("literal deferred", r, *p)
	}

	{
		r := filled(t[:])
		fmt.Println("filled", r)
	}

	{
		r, ok := plain(t)
		fmt.Println("plain", r, ok)
	}

	{
		r, err := plainDeferred(t)
		fmt.Println("plain deferred", r, err)
	}
}
