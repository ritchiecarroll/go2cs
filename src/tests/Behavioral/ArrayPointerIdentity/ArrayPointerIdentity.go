// ArrayPointerIdentity: two pointers to one array are equal, whichever conversion made each. A pointer made from a slice
// carried a header of its own over the shared elements and was compared by that header, so `(*[4]int)(s)` was unequal to
// itself and a map keyed by one pointer missed the other, with no panic.
package main

import (
	"fmt"
	"sync"
	"unsafe"
)

type Buf [4]int

type inner struct {
	k   int
	arr [4]int
}

type outer struct {
	s string
	inner
}

type big struct {
	name string
	rows [3][4]int
}

type summer interface{ Sum() int }

func (b *Buf) Sum() int { return b[0] + b[1] + b[2] + b[3] }

func (i *inner) Sum() int { return i.k }

// interfaces: an interface with methods holds the pointer in an adapter, and the pointers decide.
func interfaces() {
	s := []int{10, 20, 30, 40, 50}
	var a, b, c summer = (*Buf)(s), (*Buf)(s), (*Buf)(s[1:])
	fmt.Println("methods", a == b, a == c, a == any((*Buf)(s)), a.Sum(), c.Sum())
	pts := []inner{{k: 1}, {k: 2}}
	var f, g summer = &pts[1], (*inner)(unsafe.Add(unsafe.Pointer(&pts[0]), unsafe.Sizeof(pts[0])))
	x := outer{}
	var h, i summer = &x.inner, &x.inner
	fmt.Println("methods over an element and a field", f == g, h == i, f == h)
	m := map[summer]int{a: 1, f: 2, h: 3}
	fmt.Println("keyed by an interface", m[b], m[c], m[g], m[i], len(m))

	var byPointer, byInterface sync.Map
	byPointer.Store((*[4]int)(s), "array")
	byInterface.Store(a, "summer")
	byInterface.Store(h, "field")
	v, ok := byPointer.Load((*[4]int)(s))
	w, found := byInterface.Load(b)
	z, field := byInterface.Load(i)
	_, other := byInterface.Load(c)
	_, loaded := byPointer.LoadOrStore((*[4]int)(s), "again")
	fmt.Println("sync.Map", v, ok, w, found, z, field, other, loaded)
	type key struct {
		p *[4]int
		s summer
	}
	k := map[key]int{{(*[4]int)(s), a}: 7}
	fmt.Println("in a struct", k[key{(*[4]int)(s), b}], key{(*[4]int)(s), a} == key{(*[4]int)(s), b})
}

type scalars struct {
	a uint64
	b uint32
	c uint32
}

type tagged struct {
	hi, lo uint64
	tag    [4]byte
}

// rebuilt: a pointer made from the first byte of a value's bytes is the value's own pointer.
func rebuilt() {
	k := scalars{1, 2, 3}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), unsafe.Sizeof(k))
	p := (*scalars)(unsafe.Pointer(&b[0]))
	m := map[*scalars]int{&k: 5}
	p.c = 9
	fmt.Println("rebuilt", unsafe.Pointer(&b[0]) == unsafe.Pointer(&k), p == &k, &k == p, any(p) == any(&k), m[p], k.c)
	q := (*uint32)(unsafe.Pointer(&b[8]))
	fmt.Println("rebuilt field", q == &k.b, &k.b == q, q == &k.c, *q)

	t := tagged{1, 2, [4]byte{3, 4, 5, 6}}
	tb := unsafe.Slice((*byte)(unsafe.Pointer(&t)), unsafe.Sizeof(t))
	r := (*tagged)(unsafe.Pointer(&tb[0]))
	n := map[any]int{&t: 6}
	r.tag[1] = 7
	fmt.Println("rebuilt over an array", r == &t, &t == r, n[r], t.tag[1], tb[16:20])

	ks := []scalars{{a: 1}, {a: 2}}
	kb := unsafe.Slice((*byte)(unsafe.Pointer(&ks[0])), 32)
	e := (*scalars)(unsafe.Pointer(&kb[16]))
	fmt.Println("rebuilt element", e == &ks[1], &ks[1] == e, e == &ks[0], e.a)
}

// lengths: *[2]int and *[4]int are two types, so in an interface two pointers to one place are not equal.
func lengths() {
	a := [4]int{1, 2, 3, 4}
	s := []int{1, 2, 3, 4}
	v := outer{}
	compare("one length", (*[4]int)(a[:]), &a)
	compare("two lengths", (*[2]int)(a[:2]), &a)
	compare("two windows", (*[2]int)(s[:2]), (*[4]int)(s))
	compare("no elements and two", (*[0]int)(s[:0]), (*[2]int)(s))
	compare("a field", (*[2]int)(v.arr[:2]), &v.arr)
	compare("moved, one length", (*[4]int)(unsafe.Add(unsafe.Pointer(&a[1]), -8)), &a)
	compare("moved, two lengths", (*[2]int)(unsafe.Add(unsafe.Pointer(&s[1]), -8)), (*[4]int)(s))
	k := scalars{1, 2, 3}
	compare("over a struct", (*[1]uint64)(unsafe.Pointer(&k)), (*[2]uint64)(unsafe.Pointer(&k)))
	compare("over a struct, one length", (*[2]uint64)(unsafe.Pointer(&k)), (*[2]uint64)(unsafe.Pointer(&k)))
	var named Buf
	compare("another array type", (*[4]int)(&named), (*[4]int)(named[:]))
	compare("another array type, moved", (*[4]int)(&named), (*[4]int)(unsafe.Add(unsafe.Pointer(&named[1]), -8)))
	compare("and back", (*Buf)((*[4]int)(&named)), &named)
	compare("nil", (*[2]int)(nil), (*[4]int)(nil))
	p, moved := &a, (*[4]int)(unsafe.Add(unsafe.Pointer(&a[1]), -8))
	fmt.Println("a moved key", p == moved, map[*[4]int]int{p: 1}[moved], map[*[4]int]int{moved: 1}[p])
}

func compare(name string, x, y any) {
	m := map[any]int{x: 1}
	var s sync.Map
	s.Store(x, 1)
	_, ok := s.Load(y)
	found := false
	switch x {
	case y:
		found = true
	}
	fmt.Println("lengths:", name, x == y, y == x, m[y], ok, found)
}

func same(p, q *[4]int) bool { return p == q }

func typed() {
	var a [4]int
	s := []int{10, 20, 30, 40, 50}
	p, q, w := (*[4]int)(s), (*[4]int)(s), (*[4]int)(s[1:])
	fmt.Println("slice", p == q, p == w, same(p, q), p != q)
	fmt.Println("variable", (*[4]int)(a[:]) == &a, &a == &a, p == &a)
	b := (*Buf)(s)
	fmt.Println("defined", b == (*Buf)(s), (*[4]int)(b) == p, b == (*Buf)(s[1:]))
	var named Buf
	fmt.Println("defined variable", (*Buf)(named[:]) == &named, (*[4]int)(&named) == (*[4]int)(named[:]))
	c := a
	fmt.Println("copy", &c == &a, (*[4]int)(c[:]) == &a)

	x := outer{s: "x"}
	fmt.Println("field", (*[4]int)(x.arr[:]) == &x.arr, &x.arr == &x.inner.arr, (*[4]int)(x.arr[:]) == &a)
	var g [2][4]int
	fmt.Println("element", (*[4]int)(g[1][:]) == &g[1], (*[4]int)(g[1][:]) == &g[0])
	h := []big{{name: "h"}}
	fmt.Println("nested", (*[4]int)(h[0].rows[2][:]) == &h[0].rows[2], &h[0].rows[2] == &h[0].rows[1])
	str := []string{"a", "b", "c"}
	fmt.Println("strings", (*[2]string)(str[1:]) == (*[2]string)(str[1:]), (*[2]string)(str[1:]) == (*[2]string)(str))
	var nilp *[4]int
	fmt.Println("nil", nilp == nil, p == nil, nilp == p, nilp == (*[4]int)(nil))
	var i, j any = p, q
	fmt.Println("interface", i == j, i == any(w), i == any(b))
	i, j = &x.arr, (*[4]int)(x.arr[:])
	fmt.Println("interface over a field", i == j, any(&g[1]) == any((*[4]int)(g[1][:])), i == any(&g[1]))
}

func maps() {
	s := []int{10, 20, 30, 40, 50}
	p := (*[4]int)(s)
	m := map[*[4]int]string{p: "p"}
	m[(*[4]int)(s[1:])] = "w"
	fmt.Println("map", m[(*[4]int)(s)], m[(*[4]int)(s[1:])], len(m))
	*p = [4]int{1, 2, 3, 4}
	fmt.Println("after a whole assignment", m[p], m[(*[4]int)(s)], s)
	*(*[4]int)(unsafe.Pointer(p)) = [4]int{5, 6, 7, 8}
	fmt.Println("after an unsafe store", m[p], s)

	// a defined array nothing has used yet, asked for its identity before its first write
	var lazy Buf
	k := map[*Buf]string{&lazy: "lazy"}
	lazy[1] = 5
	fmt.Println("a zero array", k[&lazy], k[(*Buf)(lazy[:])])

	x := outer{}
	f := map[any]int{&x.arr: 1}
	x.arr[0] = 3
	x.inner = inner{k: 1, arr: [4]int{9}}
	fmt.Println("a field", f[(*[4]int)(x.arr[:])], f[&x.arr], len(f))
}

func unsafePointers() {
	var a [4]int
	s := []int{10, 20, 30, 40, 50}
	p, w := (*[4]int)(s), (*[4]int)(s[1:])
	fmt.Println("unsafe", unsafe.Pointer(&a) == unsafe.Pointer(&a[0]), unsafe.Pointer(p) == unsafe.Pointer(&s[0]),
		unsafe.Pointer(w) == unsafe.Pointer(&s[1]), unsafe.Pointer(w) == unsafe.Pointer(&s[0]))
	fmt.Println("moved", unsafe.Add(unsafe.Pointer(p), unsafe.Sizeof(s[0])) == unsafe.Pointer(w),
		unsafe.Add(unsafe.Pointer(&a), 2*unsafe.Sizeof(a[0])) == unsafe.Pointer(&a[2]))
	word := int(unsafe.Sizeof(s[0]))
	up, down := (*int)(unsafe.Add(unsafe.Pointer(&s[0]), 2*word)), (*int)(unsafe.Add(unsafe.Pointer(w), -word))
	fmt.Println("a moved element", up == &s[2], down == &s[0], up == &s[1], up == &w[1], any(up) == any(&s[2]))
	mv := map[*int]string{&s[2]: "s[2]", down: "s[0]"}
	mv[&s[0]] += "!"
	pts := []inner{{}, {}}
	fmt.Println("moved keys", mv[up], mv[down], len(mv), (*int)(unsafe.Pointer(&pts[1])) == &pts[1].k)
	um := map[unsafe.Pointer]int{unsafe.Pointer(&a): 1, unsafe.Pointer(w): 2}
	fmt.Println("unsafe map", um[unsafe.Pointer(&a[0])], um[unsafe.Pointer(&s[1])])
	first := inner{}
	head := struct{ arr [4]int }{}
	fmt.Println("struct", unsafe.Pointer(&first) == unsafe.Pointer(&first.k), unsafe.Pointer(&head) == unsafe.Pointer(&head.arr))
	bs := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	bw := (*[4]byte)(bs[4:])
	fmt.Println("another type", unsafe.Pointer((*uint32)(unsafe.Pointer(bw))) == unsafe.Pointer(bw), unsafe.Pointer((*uint32)(unsafe.Pointer(bw))) == unsafe.Pointer(&bs[4]))

	str := []string{"a", "b", "c"}
	sw := (*[2]string)(str[1:])
	n := uintptr(unsafe.Pointer(sw))
	fmt.Println("strings", unsafe.Pointer(sw) == unsafe.Pointer(&str[1]), n == uintptr(unsafe.Pointer(&str[1])))
	fmt.Println("strings by number", *(*string)(unsafe.Pointer(n)), (*(*[2]string)(unsafe.Pointer(n)))[1], *(*string)(unsafe.Pointer(n + unsafe.Sizeof(str[0]))))
}

func main() {
	typed()
	interfaces()
	rebuilt()
	lengths()
	maps()
	unsafePointers()
}
