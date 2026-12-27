// The pointer of a slice or a string that reflect answers (Value.UnsafePointer) names its first element: reflect.NewAt, unsafe.Add
// and Go's own conversion read and write the element through it, and the pointer keeps the storage alive.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type node struct {
	next *node
	v    int
}

type names []string
type text string
type flat struct{ a, b int32 }

func first(s any) any {
	v := reflect.ValueOf(s)
	return reflect.NewAt(v.Type().Elem(), v.UnsafePointer()).Elem().Interface()
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	x := 7
	fmt.Println(first([]int{5, 6}), first([]string{"a"}), *first([]*int{&x}).(*int), first([]node{{nil, 3}}).(node).v, first([]any{"q"}), first([]byte("h")))
	for _, s := range []any{[]*int(nil), []*int{}, []string{}, []node{}, []int{}, make([]node, 0, 3), []*int{&x}[:0], []*int{&x}[1:]} {
		v := reflect.ValueOf(s)
		p := reflect.NewAt(v.Type().Elem(), v.UnsafePointer())
		fmt.Println(p.Type(), p.IsNil(), v.Len(), v.Cap())
	}
	s := []int{5, 6}
	v := reflect.ValueOf(s)
	reflect.NewAt(v.Type().Elem(), unsafe.Add(v.UnsafePointer(), 8)).Elem().SetInt(9)
	fmt.Println(s)
	n := []node{{nil, 3}}
	reflect.NewAt(reflect.TypeOf(node{}), reflect.ValueOf(n).UnsafePointer()).Interface().(*node).v = 8
	fmt.Println(n[0].v)

	// The same through Go's own conversion, a second element, a named slice and an array's slice.
	try("conv int", func() any { p := (*int)(reflect.ValueOf(s).UnsafePointer()); *p = 4; return s })
	try("conv node", func() any { p := (*node)(reflect.ValueOf(n).UnsafePointer()); p.v++; return n[0].v })
	m := []node{{nil, 1}, {nil, 2}, {nil, 3}}
	try("step node", func() any {
		p := (*node)(unsafe.Add(reflect.ValueOf(m).UnsafePointer(), 2*unsafe.Sizeof(node{})))
		p.v = 30
		return m[2].v
	})
	try("step newat node", func() any {
		p := reflect.NewAt(reflect.TypeOf(node{}), unsafe.Add(reflect.ValueOf(m).UnsafePointer(), unsafe.Sizeof(node{})))
		p.Elem().Field(1)
		p.Interface().(*node).v = 20
		return m[1].v
	})
	q := names{"a", "b", "c"}
	try("named", func() any { *(*string)(reflect.ValueOf(q[1:]).UnsafePointer()) = "B"; return q })
	try("named newat", func() any {
		reflect.NewAt(reflect.TypeFor[string](), reflect.ValueOf(q[2:]).UnsafePointer()).Elem().SetString("C")
		return q
	})
	a := [4]int32{1, 2, 3, 4}
	try("array", func() any { *(*int32)(reflect.ValueOf(a[2:]).UnsafePointer()) = 33; return a })
	try("array field", func() any {
		var w struct {
			p *int
			a [4]int32
		}
		*(*int32)(reflect.ValueOf(w.a[1:]).UnsafePointer()) = 7
		return w.a
	})
	try("addressable", func() any {
		w := struct{ S []string }{[]string{"x", "y"}}
		*(*string)(reflect.ValueOf(&w).Elem().Field(0).UnsafePointer()) = "X"
		return w.S
	})
	b := []byte("hello")
	try("bytes", func() any { return unsafe.String((*byte)(reflect.ValueOf(b).UnsafePointer()), 3) })
	try("bytes slice", func() any {
		unsafe.Slice((*byte)(reflect.ValueOf(b).UnsafePointer()), 5)[1] = 'E'
		return string(b)
	})
	try("bytes array", func() any { return *(*[4]byte)(reflect.ValueOf(b).UnsafePointer()) })
	try("bytes u32", func() any { return *(*uint32)(reflect.ValueOf(b).UnsafePointer()) })
	f := []flat{{1, 2}, {3, 4}}
	try("flat", func() any { return *(*int32)(unsafe.Add(reflect.ValueOf(f).UnsafePointer(), 12)) })
	try("flat newat", func() any {
		return reflect.NewAt(reflect.TypeFor[int32](), unsafe.Add(reflect.ValueOf(f).UnsafePointer(), 4)).Elem().Int()
	})
	try("node first field", func() any {
		return *(**node)(reflect.ValueOf(m).UnsafePointer()) == nil
	})

	// Strings.
	h := "hello"
	try("string byte", func() any { return *(*byte)(reflect.ValueOf(h).UnsafePointer()) })
	try("string newat", func() any { return first2(h) })
	try("string step", func() any { return *(*byte)(unsafe.Add(reflect.ValueOf(h).UnsafePointer(), 4)) })
	try("string text", func() any { return unsafe.String((*byte)(reflect.ValueOf(text("abc")).UnsafePointer()), 3) })
	try("string sub", func() any { return *(*byte)(reflect.ValueOf(h[1:]).UnsafePointer()) })
	try("string empty", func() any { return reflect.NewAt(reflect.TypeFor[byte](), reflect.ValueOf("").UnsafePointer()).Type() })
	try("string data", func() any { return reflect.ValueOf(h).UnsafePointer() == unsafe.Pointer(unsafe.StringData(h)) })

	// One number, whichever way it is asked.
	for _, e := range []any{s, n, q, b, []any{1}, []*int{&x}, f} {
		v := reflect.ValueOf(e)
		fmt.Println(uintptr(v.UnsafePointer()) == v.Pointer(), v.UnsafePointer() == v.UnsafePointer(), v.UnsafePointer() == v.Index(0).Addr().UnsafePointer(), v.UnsafePointer() == v.Slice(0, 1).UnsafePointer())
	}
	fmt.Println(reflect.ValueOf(s).UnsafePointer() == unsafe.Pointer(&s[0]), reflect.ValueOf(n).UnsafePointer() == unsafe.Pointer(&n[0]), reflect.ValueOf(q).UnsafePointer() == unsafe.Pointer(&q[0]))
	fmt.Println(reflect.ValueOf([]int(nil)).UnsafePointer() == nil, reflect.ValueOf([]node(nil)).UnsafePointer() == nil, reflect.ValueOf([]int{}).UnsafePointer() == nil)

	// The pointer keeps the slice.
	p := func() unsafe.Pointer { return reflect.ValueOf([]node{{nil, 11}, {nil, 12}}).UnsafePointer() }()
	i := func() unsafe.Pointer { return reflect.ValueOf([]int{21, 22}).UnsafePointer() }()
	for range 3 {
		runtime.GC()
		_ = make([]byte, 1<<20)
	}
	try("kept", func() any { return []int{(*node)(p).v, *(*int)(i), *(*int)(unsafe.Add(i, 8))} })

	// Elements that are arrays, slices, funcs, interfaces and values of no size.
	try("arrays", func() any {
		w := [][2]int{{1, 2}, {3, 4}}
		(*[2]int)(unsafe.Add(reflect.ValueOf(w).UnsafePointer(), 16))[1] = 40
		reflect.NewAt(reflect.TypeOf(w).Elem(), reflect.ValueOf(w).UnsafePointer()).Elem().Index(0).SetInt(10)
		return w
	})
	try("slices", func() any {
		w := [][]int{{1}, {2}}
		*(*[]int)(unsafe.Add(reflect.ValueOf(w).UnsafePointer(), unsafe.Sizeof(w[0]))) = []int{3, 4}
		return w
	})
	try("anys", func() any { w := []any{1, "b"}; *(*any)(reflect.ValueOf(w).UnsafePointer()) = 2.5; return w })
	try("funcs", func() any {
		w := []func() int{func() int { return 3 }}
		return (*(*func() int)(reflect.ValueOf(w).UnsafePointer()))()
	})
	try("no size", func() any { return first([]struct{}{{}, {}}) })

	// A map keyed by it.
	seen := map[unsafe.Pointer]int{reflect.ValueOf(m).UnsafePointer(): 1}
	fmt.Println(seen[reflect.ValueOf(m).UnsafePointer()], seen[reflect.ValueOf(m[1:]).UnsafePointer()])

	// A length of zero with storage behind it.
	z := make([]node, 0, 3)
	try("len 0", func() any { (*node)(reflect.ValueOf(z).UnsafePointer()).v = 5; return z[:1][0].v })
	zi := make([]int, 0, 3)
	try("len 0 int", func() any {
		reflect.NewAt(reflect.TypeFor[int](), reflect.ValueOf(zi).UnsafePointer()).Elem().SetInt(6)
		return zi[:1]
	})
	// The number turned back.
	try("number", func() any {
		return reflect.NewAt(reflect.TypeFor[node](), unsafe.Pointer(reflect.ValueOf(z[:0:0]).Pointer())).Type()
	})
	try("number int", func() any {
		return reflect.NewAt(reflect.TypeFor[int](), unsafe.Pointer(reflect.ValueOf([]int{}).Pointer())).Type()
	})
	try("number node", func() any {
		return reflect.NewAt(reflect.TypeFor[node](), unsafe.Pointer(reflect.ValueOf(n).Pointer())).Type()
	})
	runtime.KeepAlive(z)
}

func first2(s string) any {
	return reflect.NewAt(reflect.TypeFor[byte](), reflect.ValueOf(s).UnsafePointer()).Elem().Interface()
}
