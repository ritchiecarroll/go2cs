package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type num struct {
	a int64
	n int
}
type str struct {
	a string
	n int
}
type wide struct {
	k key
	n int32
}
type kk [2]key
type kks struct{ k kk }
type head struct {
	magic [4]byte
	size  uint32
	tail  [2]uint16
}
type emb struct {
	head
	s []int
}
type outer struct {
	in more
	m  map[string]int
}

var glob = more{[2]int64{1, 2}, 3}
var globs = []outer{{in: more{n: 1}}, {in: more{n: 2}}}

func first(p *int64) *more { return (*more)(unsafe.Pointer(p)) }
func as[T, E any](p *E) *T { return (*T)(unsafe.Pointer(p)) }

// The same pointer by other ways: an array pointer, a view of another element type, a number, reflect.
func through() {
	try("value", func() {
		t := &more{[2]int64{1, 2}, 3}
		v := *(*more)(unsafe.Pointer(&t.a[0]))
		v.a[0] = 9
		fmt.Println("value", v, *t)
		p := &t.a[0]
		*(*more)(unsafe.Pointer(p)) = more{[2]int64{5, 6}, 7}
		fmt.Println(*t, *p, first(&t.a[0]) == t, as[more](&t.a[0]) == t)
		*t = more{[2]int64{7, 8}, 9}
		fmt.Println(*p, (*more)(unsafe.Pointer(p)).n)
		for i := range t.a {
			q := &t.a[i]
			if i == 0 {
				fmt.Println((*more)(unsafe.Pointer(q)).n, *q)
			}
		}
	})
	try("array of it", func() {
		t := &more{[2]int64{1, 2}, 3}
		p, q := (*[2]int64)(unsafe.Pointer(&t.a[0])), (*[1]int64)(unsafe.Pointer(&t.a[0]))
		p[1], q[0] = 20, 10
		fmt.Println("array of it", p == &t.a, t.a, len(q))
		fmt.Println((*more)(unsafe.Pointer(p)) == t, (*more)(unsafe.Pointer(p)).n, (*more)(unsafe.Pointer(q)) == t, (*more)(unsafe.Pointer(&q[0])).n)
		r := (*[1]int64)(unsafe.Pointer(&t.a))
		fmt.Println((*more)(unsafe.Pointer(r)) == t, (*more)(unsafe.Pointer(r)).n)
		k := &wide{key{1, 2}, 5}
		d := (*key)(unsafe.Pointer(&k.k[0]))
		d[3] = 4
		fmt.Println(d == &k.k, k.k, (*wide)(unsafe.Pointer(d)) == k, (*wide)(unsafe.Pointer(&k.k[0])).n)
		m := &kks{}
		fmt.Println((*kks)(unsafe.Pointer(&m.k[0][0])) == m, (*kks)(unsafe.Pointer(&m.k[0])) == m, (*kk)(unsafe.Pointer(&m.k[0])) == &m.k)
	})
	try("views", func() {
		t := &more{[2]int64{1, 2}, 3}
		b := (*[16]byte)(unsafe.Pointer(&t.a[0]))
		fmt.Println("views", b[8], (*more)(unsafe.Pointer(b)) == t, (*more)(unsafe.Pointer(&b[0])) == t, (*more)(unsafe.Pointer(&b[0])).n)
		w := (*uint32)(unsafe.Pointer(&t.a[0]))
		fmt.Println(*w, (*more)(unsafe.Pointer(w)) == t, (*more)(unsafe.Pointer(w)).n)
		fmt.Println((*more)(ptr(unsafe.Pointer(&t.a[0]))).n, (*more)(unsafe.Add(unsafe.Pointer(&t.a[0]), 0)) == t)
	})
	try("places", func() {
		fmt.Println("places", (*more)(unsafe.Pointer(&glob.a[0])) == &glob, (*outer)(unsafe.Pointer(&globs[1].in.a[0])) == &globs[1])
		(*outer)(unsafe.Pointer(&globs[1].in.a[0])).m = map[string]int{"a": 1}
		(*more)(unsafe.Pointer(&globs[1].in.a[0])).n = 5
		fmt.Println(globs[1])
		e := &emb{}
		(*emb)(unsafe.Pointer(&e.magic[0])).s = []int{1}
		(*head)(unsafe.Pointer(&e.magic[0])).size = 4
		fmt.Println(*e, (*head)(unsafe.Pointer(&e.magic[0])) == &e.head)
		var loc outer
		p := &loc.in.a[0]
		*p = 3
		(*outer)(unsafe.Pointer(p)).in.n = 4
		fmt.Println(loc)
		m := [2][4]byte{}
		n := (*only)(unsafe.Pointer(&m[1][0]))
		n.a[0] = 6
		fmt.Println(m, n == (*only)(unsafe.Pointer(&m[1])))
	})
	try("number", func() {
		t := &more{[2]int64{1, 2}, 3}
		fmt.Println("number", (*more)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.a[0])))).n, (*more)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.a)))) == t)
		n := reflect.NewAt(reflect.TypeOf(more{}), unsafe.Pointer(&t.a[0])).Interface().(*more)
		f := reflect.ValueOf(t).Elem().Field(0)
		fmt.Println(n == t, n.n, (*more)(f.Index(0).Addr().UnsafePointer()) == t, (*more)(f.Addr().UnsafePointer()).n)
		fmt.Println((*more)(reflect.ValueOf(&t.a).UnsafePointer()) == t, (*more)(reflect.ValueOf(&t.a[0]).UnsafePointer()).n)
		u, v := &num{1, 2}, &str{"1", 2}
		fmt.Println((*num)(reflect.ValueOf(&u.a).UnsafePointer()) == u, (*str)(reflect.ValueOf(&v.a).UnsafePointer()) == v)
		fmt.Println((*str)(unsafe.Pointer(uintptr(unsafe.Pointer(&v.a)))).n)
	})
	// The element's own pointer is as before: equal to another of the same element, as a map's key and through a slice.
	try("equal", func() {
		k := &wide{key{1, 2}, 5}
		p, q := &k.k[0], &k.k[0]
		s := k.k[:]
		var i any = p
		fmt.Println("equal", p == q, p == &s[0], unsafe.Pointer(p) == unsafe.Pointer(k), map[*byte]int{p: 1}[q], map[*byte]int{&s[0]: 1}[q], i == any(q))
		k.k = key{7}
		*p++
		fmt.Println(*p, *q, s[0], k.k)
	})
	// A struct read over the bytes of a buffer stays what it was.
	try("bytes", func() {
		buf := []byte{'M', 'A', 'G', 'I', 1, 0, 0, 0, 2, 0, 3, 0, 9, 9}
		h := (*head)(unsafe.Pointer(&buf[0]))
		fmt.Println("bytes", string(h.magic[:]), h.size, h.tail[1])
		h.size, h.magic[1] = 7, 'x'
		g := (*head)(unsafe.Pointer(&buf[2]))
		g.tail[1] = 0x0506
		fmt.Println(buf, g.magic[1], g.size)
		var arr [12]byte
		a, b := (*head)(unsafe.Pointer(&arr[0])), (*head)(unsafe.Pointer(&arr))
		a.size = 5
		b.size++
		b.tail[0] = 3
		fmt.Println(arr, a == b)
	})
}
