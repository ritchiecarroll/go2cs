package main

import (
	"fmt"
	"sync"
	"unsafe"
)

func show(name string, v any) { fmt.Println(name, v) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

var n = 7
var gup unsafe.Pointer

func param(up unsafe.Pointer) bool {
	p := &up
	f := func() bool { return up == nil }
	*p = unsafe.Pointer(&n)
	return f()
}

func paramNil(up unsafe.Pointer) bool {
	p := &up
	f := func() bool { return up == nil }
	return f() && p != nil
}

func named() (up unsafe.Pointer) {
	p := &up
	defer func() {
		if up == nil {
			*p = unsafe.Pointer(&n)
		}
	}()
	return up
}

func namedErr(fail bool) (up unsafe.Pointer, err error) {
	set := func(q *unsafe.Pointer) { *q = nil }
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("got %v, up nil %v", r, up == nil)
		}
	}()
	set(&up)
	if fail {
		panic("fail")
	}
	return
}

func global() bool {
	p := &gup
	f := func() bool { return gup == nil }
	return f() && *p == nil
}

func gen[T any](x T) (unsafe.Pointer, bool) {
	var up unsafe.Pointer
	p := &up
	f := func() bool { return up == nil }
	b := f()
	*p = unsafe.Pointer(&x)
	return up, b && !f()
}

type ptr unsafe.Pointer
type alias = unsafe.Pointer

func main() {
	try("read", func() {
		var up unsafe.Pointer
		p := &up
		isNil := func() bool { return up == nil }
		show("read", isNil() && p != nil)
	})
	try("alias", func() {
		var up alias
		p := &up
		isNil := func() bool { return up == nil }
		show("alias", isNil() && *p == nil)
	})
	try("defined", func() {
		var up ptr
		p := &up
		isNil := func() bool { return up == nil }
		show("defined", isNil() && *p == nil)
	})
	try("store", func() {
		var up unsafe.Pointer
		p := &up
		set := func(q unsafe.Pointer) { up = q }
		set(unsafe.Pointer(&n))
		show("store", *(*int)(*p))
		set(nil)
		show("store nil", *p == nil)
		set(unsafe.Pointer(&n))
		show("store again", *(*int)(up))
	})
	try("store outside", func() {
		var up unsafe.Pointer
		p := &up
		isNil := func() bool { return up == nil }
		up = unsafe.Pointer(&n)
		show("store outside", !isNil() && *p != nil)
	})
	try("declared pair", func() {
		up, two := unsafe.Pointer(&n), 2
		p := &up
		isNil := func() bool { return up == nil }
		show("declared pair", !isNil() && *p != nil && two == 2)
	})
	try("declared from a call", func() {
		up, ok := gen(5)
		p := &up
		isNil := func() bool { return up == nil }
		show("declared from a call", !isNil() && *p != nil && ok)
	})
	try("copy", func() {
		var up unsafe.Pointer
		p := &up
		get := func() unsafe.Pointer { return up }
		q := get()
		show("copy", q == nil && *p == nil)
	})
	try("uintptr", func() {
		var up unsafe.Pointer
		p := &up
		num := func() uintptr { return uintptr(up) }
		show("uintptr", num())
		_ = p
	})
	try("any", func() {
		var up unsafe.Pointer
		p := &up
		box := func() any { return up }
		b := box()
		show("any nil", b == nil)
		fmt.Printf("%T %v\n", b, b == any(unsafe.Pointer(nil)))
		_ = p
	})
	try("address", func() {
		var up unsafe.Pointer
		addr := func() *unsafe.Pointer { return &up }
		show("address", *addr() == nil)
		*addr() = unsafe.Pointer(&n)
		show("address set", *(*int)(up))
	})
	try("goroutine", func() {
		var up unsafe.Pointer
		p := &up
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			if up == nil {
				up = unsafe.Pointer(&n)
			}
		}()
		wg.Wait()
		show("goroutine", *(*int)(*p))
	})
	try("defer", func() {
		var up unsafe.Pointer
		p := &up
		defer func() { show("defer", up == nil && *p == nil) }()
	})
	try("nested", func() {
		var up unsafe.Pointer
		p := &up
		f := func() func() bool { return func() bool { return up == nil } }
		show("nested", f()())
		_ = p
	})
	try("convert", func() {
		var up unsafe.Pointer
		p := &up
		f := func() *int { return (*int)(up) }
		show("convert", f() == nil)
		*p = unsafe.Pointer(&n)
		show("convert set", *f())
	})
	try("add", func() {
		var up unsafe.Pointer
		p := &up
		f := func() uintptr { return uintptr(unsafe.Add(up, 8)) }
		show("add", f())
		_ = p
	})
	try("compare", func() {
		var a, b unsafe.Pointer
		pa, pb := &a, &b
		f := func() bool { return a == b }
		show("compare", f() && *pa == *pb)
	})
	try("swap", func() {
		a, b := unsafe.Pointer(nil), unsafe.Pointer(&n)
		pa, pb := &a, &b
		f := func() { a, b = b, a }
		f()
		show("swap", *pb == nil && *(*int)(*pa) == 7)
		f()
		show("swap back", a == nil && *(*int)(b) == 7)
	})
	try("switch", func() {
		var up unsafe.Pointer
		p := &up
		f := func() string {
			switch up {
			case nil:
				return "nil"
			}
			return "set"
		}
		show("switch", f())
		*p = unsafe.Pointer(&n)
		show("switch set", f())
	})
	try("loop", func() {
		for i := 0; i < 2; i++ {
			var up unsafe.Pointer
			p := &up
			f := func() bool { return up == nil }
			show("loop", f())
			*p = unsafe.Pointer(&n)
			show("loop set", f())
		}
	})
	try("array", func() {
		var a [2]unsafe.Pointer
		p := &a[1]
		f := func() bool { return a[1] == nil }
		show("array", f() && *p == nil)
	})
	try("struct", func() {
		var s struct{ up unsafe.Pointer }
		p := &s.up
		f := func() bool { return s.up == nil }
		show("struct", f() && *p == nil)
	})
	try("deref of nil", func() {
		var pp *unsafe.Pointer
		show("deref of nil", *pp == nil)
	})
	try("deref of nil in a closure", func() {
		var pp *unsafe.Pointer
		q := &pp
		f := func() bool { return *pp == nil }
		show("deref of nil in a closure", f())
		_ = q
	})
	try("param", func() { show("param", param(nil)) })
	try("paramNil", func() { show("paramNil", paramNil(nil)) })
	try("named", func() { show("named", *(*int)(named())) })
	try("namedErr", func() {
		up, err := namedErr(false)
		fmt.Println(up == nil, err)
		up, err = namedErr(true)
		fmt.Println(up == nil, err)
	})
	try("global", func() { show("global", global()) })
	try("gen", func() {
		q, ok := gen(5)
		fmt.Println(*(*int)(q), ok)
	})
	more()
}
