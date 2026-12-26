package main

import (
	"fmt"
	"unsafe"
)

func two() (unsafe.Pointer, error) { return nil, nil }

func give(up *unsafe.Pointer, v unsafe.Pointer) { *up = v }

func namedMany() (a, b unsafe.Pointer) {
	defer func() { a, b = b, a }()
	give(&a, unsafe.Pointer(&n))
	return a, b
}

func namedPlain(set bool) (up unsafe.Pointer) {
	f := func() bool { return up == nil }
	p := &up
	if set {
		*p = unsafe.Pointer(&n)
	}
	fmt.Println("namedPlain", f())
	return
}

func deferArg() {
	var up unsafe.Pointer
	p := &up
	defer func(q unsafe.Pointer) { fmt.Println("deferArg", q == nil, up == nil, *p == nil) }(up)
	up = unsafe.Pointer(&n)
}

type node struct {
	next unsafe.Pointer
	v    int
}

func (d node) nextOf() unsafe.Pointer {
	up := d.next
	p := &up
	f := func() unsafe.Pointer { return up }
	_ = p
	return f()
}

func more() {
	try("tuple", func() {
		var up unsafe.Pointer
		var err error
		p := &up
		f := func() { up, err = two() }
		f()
		fmt.Println("tuple", up == nil, *p == nil, err)
	})
	try("comma ok", func() {
		m := map[string]unsafe.Pointer{"a": nil, "b": unsafe.Pointer(&n)}
		var up unsafe.Pointer
		var ok bool
		p := &up
		f := func(k string) { up, ok = m[k] }
		f("b")
		fmt.Println("comma ok", *(*int)(*p), ok)
		f("a")
		fmt.Println("comma ok", *p == nil, ok)
		f("c")
		fmt.Println("comma ok", *p == nil, ok)
	})
	try("range", func() {
		var up unsafe.Pointer
		p := &up
		f := func() {
			for _, up = range []unsafe.Pointer{unsafe.Pointer(&n), nil} {
				fmt.Println("range", up == nil, *p == nil)
			}
		}
		f()
	})
	try("select", func() {
		c := make(chan unsafe.Pointer, 1)
		c <- nil
		var up unsafe.Pointer
		p := &up
		f := func() {
			select {
			case up = <-c:
				fmt.Println("select", up == nil, *p == nil)
			}
		}
		f()
	})
	try("params", func() {
		f := func(up unsafe.Pointer) func() bool {
			give(&up, up)
			return func() bool { return up == nil }
		}
		fmt.Println("params", f(nil)(), f(unsafe.Pointer(&n))())
	})
	try("list", func() {
		a := node{v: 1}
		b := node{next: unsafe.Pointer(&a), v: 2}
		fmt.Println("list", (*node)(b.nextOf()).v, a.nextOf() == nil)
	})
	try("append", func() {
		var up unsafe.Pointer
		p := &up
		f := func() []unsafe.Pointer { return append([]unsafe.Pointer{up}, up) }
		fmt.Println("append", len(f()), f()[1] == nil, *p == nil)
	})
	try("literal", func() {
		var up unsafe.Pointer
		p := &up
		f := func() node { return node{up, 3} }
		fmt.Println("literal", f().next == nil, f() == node{*p, 3})
	})
	try("print", func() {
		var up unsafe.Pointer
		p := &up
		f := func() string { return fmt.Sprintf("%v %p %T", up, up, up) }
		fmt.Println("print", f(), *p == nil)
	})
	try("cas", func() {
		var up unsafe.Pointer
		p := &up
		f := func(old, new unsafe.Pointer) bool {
			if up == old {
				up = new
				return true
			}
			return false
		}
		fmt.Println("cas", f(nil, unsafe.Pointer(&n)), f(nil, nil), f(*p, nil), *p == nil)
	})
	try("many", func() {
		a, b := namedMany()
		fmt.Println("many", a == nil, b == nil)
		fmt.Println(namedPlain(false) == nil, namedPlain(true) == nil)
		deferArg()
	})
	try("package", func() {
		p := &gup
		f := func() { gup = unsafe.Pointer(&n) }
		defer func() { gup = nil }()
		f()
		fmt.Println("package", *(*int)(*p))
	})
}
