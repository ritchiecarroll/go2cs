package main

import (
	"fmt"
	"go2cs/HeaderStoresHandedOn/header"
	"go2cs/HeaderStoresHandedOn/storer"
	"unsafe"
)

// Stores through an interface's header whose pointer this package makes only from a *any, or another package makes: each has
// to reach the interface (issue 67).

type eface struct{ rtype, data unsafe.Pointer }

func viewOf(i *any) *eface { return (*eface)(unsafe.Pointer(i)) }

type node struct{ next, prev unsafe.Pointer }

func main() {
	try := func(name string, f func(k, src *any)) {
		var k any = "old"
		var src any = 42.5
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println(name, "panic", r)
				}
			}()
			f(&k, &src)
		}()
		fmt.Printf("%s: %v %T\n", name, k, k)
	}

	try("own whole", func(k, src *any) { *viewOf(k) = *viewOf(src) })
	try("own fields", func(k, src *any) { e, s := viewOf(k), viewOf(src); e.rtype = s.rtype; e.data = s.data })
	try("own pair", func(k, src *any) { e, s := viewOf(k), viewOf(src); e.rtype, e.data = s.rtype, s.data })
	try("own data", func(k, src *any) { x := "new"; viewOf(k).data = unsafe.Pointer(&x) })
	try("own nil", func(k, src *any) { *viewOf(k) = eface{} })
	try("copy", func(k, src *any) { storer.Copy(header.Of(k), header.Of(src)) })
	try("fields", func(k, src *any) { storer.Fields(header.Of(k), header.Of(src)) })
	try("one by one", func(k, src *any) { storer.OneByOne(header.Of(k), header.Of(src)) })
	try("data", func(k, src *any) { x := "new"; storer.Data(header.Of(k), unsafe.Pointer(&x)) })
	try("kept", func(k, src *any) { storer.Kept(header.Of(k), header.Of(src)) })
	try("clear", func(k, src *any) { storer.Clear(header.Of(k)) })
	try("method", func(k, src *any) { storer.Method(header.Of(k), header.Of(src)) })
	try("closure", func(k, src *any) { storer.InClosure(header.Of(k), header.Of(src)) })
	try("moved", func(k, src *any) {
		x := "new"
		storer.Moved(header.Of(k), &header.Plain{A: unsafe.Pointer(&x), B: unsafe.Pointer(&x)})
	})

	generics()
	clauses()

	// A struct of the same shape that views no interface.
	var n node
	n.next, n.prev = unsafe.Pointer(&n), nil
	p := &n
	p.prev = p.next
	q := (*node)(p.next)
	q.next = nil
	fmt.Println(n.next == nil, n.prev == unsafe.Pointer(&n))
}
