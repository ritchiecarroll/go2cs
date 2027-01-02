package main

// ManyWaysToAnInlineArray asks one question of an array field that a struct holds in its own bytes: are
// all the pointers to it one pointer? There are 19 such fields, in structs inside arrays inside structs,
// and the struct stands in seven places: on its own, in a variable, in a slice, in an array, and laid
// over the memory of a []byte and of a []uint64. Each array is named in 14 ways (reflect's pointer, a
// conversion of a moved pointer, a conversion to a shorter array, a number, the address of the first
// element, ...), and each two of them must be equal, be one key of a map and be one number. The program
// prints a line for each place, and one more for each answer that is not Go's.

import (
	"fmt"
	"reflect"
	"unsafe"
)

type T struct {
	A int64
	C [2]uint64
}
type key [4]int32
type V struct {
	K key
	S int16
	D [3]uint16
}
type Ts [2]T
type Vs [3]V
type W struct {
	H int32
	V V
	E [2]uint32
}
type U struct {
	H   int64
	Arr [2]T
	N   Ts
	Vp  [2]V
	Vn  Vs
	Ws  [2]W
	Q   [5]byte
}

// Two names of one array, asked in every way a pointer can be compared.
type way struct {
	name string
	f    func() unsafe.Pointer
}

var answers, unlike int

func check(name string, got ...bool) {
	for i, ok := range got {
		answers++
		if !ok {
			unlike++
			fmt.Println("  unlike:", name, i)
		}
	}
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			unlike++
			fmt.Println("  panic:", name, e)
		}
	}()
	f()
}

func pairs(ways []way) {
	for i, a := range ways {
		for _, b := range ways[i+1:] {
			try(a.name+" "+b.name, func() {
				s, t := a.f(), b.f()
				check(a.name+" "+b.name, s == t, map[unsafe.Pointer]int{s: 1}[t] == 1, map[unsafe.Pointer]int{t: 1}[s] == 1, uintptr(s) == uintptr(t))
			})
		}
	}
}

func same[T comparable](a, b T) bool { return a == b }

func words(name string, x *U, v reflect.Value, o uintptr) {
	answers, unlike = 0, 0
	p := v.Addr().Interface().(*[2]uint64)
	add := unsafe.Add(unsafe.Pointer(x), o)
	num := uintptr(unsafe.Pointer(x)) + o
	q := (*[2]uint64)(add)
	l := (*[1]uint64)(add)
	pairs([]way{
		{"reflect", func() unsafe.Pointer { return unsafe.Pointer(p) }},
		{"converted", func() unsafe.Pointer { return unsafe.Pointer(q) }},
		{"shorter", func() unsafe.Pointer { return unsafe.Pointer(l) }},
		{"moved", func() unsafe.Pointer { return add }},
		{"number", func() unsafe.Pointer { return unsafe.Pointer(num) }},
		{"UnsafePointer", func() unsafe.Pointer { return v.Addr().UnsafePointer() }},
		{"UnsafeAddr", func() unsafe.Pointer { return unsafe.Pointer(v.UnsafeAddr()) }},
		{"first of reflect's", func() unsafe.Pointer { return unsafe.Pointer(&p[0]) }},
		{"first of converted", func() unsafe.Pointer { return unsafe.Pointer(&q[0]) }},
		{"Index(0)", func() unsafe.Pointer { return v.Index(0).Addr().UnsafePointer() }},
		{"Index(0) as pointer", func() unsafe.Pointer { return unsafe.Pointer(v.Index(0).Addr().Interface().(*uint64)) }},
		{"element", func() unsafe.Pointer { return unsafe.Pointer((*uint64)(add)) }},
		{"number as element", func() unsafe.Pointer { return unsafe.Pointer((*uint64)(unsafe.Pointer(num))) }},
		{"number as bytes", func() unsafe.Pointer { return unsafe.Pointer((*[1]byte)(unsafe.Pointer(num))) }},
	})
	try("typed", func() {
		n := (*[2]uint64)(unsafe.Pointer(num))
		a, b := *n, n[0]
		n[0]++
		c := p[0] - b
		n[0]--
		check("typed", p == q, map[*[2]uint64]int{p: 1}[q] == 1, any(p) == any(q), p == n, q == n, any(p) == any(n), map[any]int{n: 1}[p] == 1,
			map[*[2]uint64]int{p: 1}[n] == 1, a == *p, same(b, p[0]), c == 1, len(n) == 2)
	})
	try("last element", func() {
		n := (*[2]uint64)(unsafe.Pointer(num))
		e := unsafe.Add(add, 1*unsafe.Sizeof(q[0]))
		check("last element", &p[1] == &q[1], &n[1] == &p[1], &p[:][1] == &q[1], unsafe.Pointer(&q[1]) == e, unsafe.Pointer(&p[1]) == e, &p[0] != &q[1])
	})
	try("store", func() {
		q[1] = 7
		p[0] = 8
		l[0]++
		*(*uint64)(unsafe.Pointer(num))++
		fmt.Println(name, answers, unlike, v.Interface(), *p, *q, *l, p[:], q[:])
	})
}

func keys(name string, x *U, v reflect.Value, o uintptr) {
	answers, unlike = 0, 0
	p := v.Addr().Interface().(*key)
	add := unsafe.Add(unsafe.Pointer(x), o)
	num := uintptr(unsafe.Pointer(x)) + o
	q := (*key)(add)
	l := (*[3]int32)(add)
	pairs([]way{
		{"reflect", func() unsafe.Pointer { return unsafe.Pointer(p) }},
		{"converted", func() unsafe.Pointer { return unsafe.Pointer(q) }},
		{"shorter", func() unsafe.Pointer { return unsafe.Pointer(l) }},
		{"moved", func() unsafe.Pointer { return add }},
		{"number", func() unsafe.Pointer { return unsafe.Pointer(num) }},
		{"UnsafePointer", func() unsafe.Pointer { return v.Addr().UnsafePointer() }},
		{"UnsafeAddr", func() unsafe.Pointer { return unsafe.Pointer(v.UnsafeAddr()) }},
		{"first of reflect's", func() unsafe.Pointer { return unsafe.Pointer(&p[0]) }},
		{"first of converted", func() unsafe.Pointer { return unsafe.Pointer(&q[0]) }},
		{"Index(0)", func() unsafe.Pointer { return v.Index(0).Addr().UnsafePointer() }},
		{"Index(0) as pointer", func() unsafe.Pointer { return unsafe.Pointer(v.Index(0).Addr().Interface().(*int32)) }},
		{"element", func() unsafe.Pointer { return unsafe.Pointer((*int32)(add)) }},
		{"number as element", func() unsafe.Pointer { return unsafe.Pointer((*int32)(unsafe.Pointer(num))) }},
		{"number as bytes", func() unsafe.Pointer { return unsafe.Pointer((*[1]byte)(unsafe.Pointer(num))) }},
	})
	try("typed", func() {
		n := (*key)(unsafe.Pointer(num))
		a, b := *n, n[0]
		n[0]++
		c := p[0] - b
		n[0]--
		check("typed", p == q, map[*key]int{p: 1}[q] == 1, any(p) == any(q), p == n, q == n, any(p) == any(n), map[any]int{n: 1}[p] == 1,
			map[*key]int{p: 1}[n] == 1, a == *p, same(b, p[0]), c == 1, len(n) == 4)
	})
	try("last element", func() {
		n := (*key)(unsafe.Pointer(num))
		e := unsafe.Add(add, 3*unsafe.Sizeof(q[0]))
		check("last element", &p[3] == &q[3], &n[3] == &p[3], &p[:][3] == &q[3], unsafe.Pointer(&q[3]) == e, unsafe.Pointer(&p[3]) == e, &p[0] != &q[3])
	})
	try("store", func() {
		q[3] = 7
		p[0] = 8
		l[0]++
		*(*int32)(unsafe.Pointer(num))++
		fmt.Println(name, answers, unlike, v.Interface(), *p, *q, *l, p[:], q[:])
	})
}

func shorts(name string, x *U, v reflect.Value, o uintptr) {
	answers, unlike = 0, 0
	p := v.Addr().Interface().(*[3]uint16)
	add := unsafe.Add(unsafe.Pointer(x), o)
	num := uintptr(unsafe.Pointer(x)) + o
	q := (*[3]uint16)(add)
	l := (*[2]uint16)(add)
	pairs([]way{
		{"reflect", func() unsafe.Pointer { return unsafe.Pointer(p) }},
		{"converted", func() unsafe.Pointer { return unsafe.Pointer(q) }},
		{"shorter", func() unsafe.Pointer { return unsafe.Pointer(l) }},
		{"moved", func() unsafe.Pointer { return add }},
		{"number", func() unsafe.Pointer { return unsafe.Pointer(num) }},
		{"UnsafePointer", func() unsafe.Pointer { return v.Addr().UnsafePointer() }},
		{"UnsafeAddr", func() unsafe.Pointer { return unsafe.Pointer(v.UnsafeAddr()) }},
		{"first of reflect's", func() unsafe.Pointer { return unsafe.Pointer(&p[0]) }},
		{"first of converted", func() unsafe.Pointer { return unsafe.Pointer(&q[0]) }},
		{"Index(0)", func() unsafe.Pointer { return v.Index(0).Addr().UnsafePointer() }},
		{"Index(0) as pointer", func() unsafe.Pointer { return unsafe.Pointer(v.Index(0).Addr().Interface().(*uint16)) }},
		{"element", func() unsafe.Pointer { return unsafe.Pointer((*uint16)(add)) }},
		{"number as element", func() unsafe.Pointer { return unsafe.Pointer((*uint16)(unsafe.Pointer(num))) }},
		{"number as bytes", func() unsafe.Pointer { return unsafe.Pointer((*[1]byte)(unsafe.Pointer(num))) }},
	})
	try("typed", func() {
		n := (*[3]uint16)(unsafe.Pointer(num))
		a, b := *n, n[0]
		n[0]++
		c := p[0] - b
		n[0]--
		check("typed", p == q, map[*[3]uint16]int{p: 1}[q] == 1, any(p) == any(q), p == n, q == n, any(p) == any(n), map[any]int{n: 1}[p] == 1,
			map[*[3]uint16]int{p: 1}[n] == 1, a == *p, same(b, p[0]), c == 1, len(n) == 3)
	})
	try("last element", func() {
		n := (*[3]uint16)(unsafe.Pointer(num))
		e := unsafe.Add(add, 2*unsafe.Sizeof(q[0]))
		check("last element", &p[2] == &q[2], &n[2] == &p[2], &p[:][2] == &q[2], unsafe.Pointer(&q[2]) == e, unsafe.Pointer(&p[2]) == e, &p[0] != &q[2])
	})
	try("store", func() {
		q[2] = 7
		p[0] = 8
		l[0]++
		*(*uint16)(unsafe.Pointer(num))++
		fmt.Println(name, answers, unlike, v.Interface(), *p, *q, *l, p[:], q[:])
	})
}

func halves(name string, x *U, v reflect.Value, o uintptr) {
	answers, unlike = 0, 0
	p := v.Addr().Interface().(*[2]uint32)
	add := unsafe.Add(unsafe.Pointer(x), o)
	num := uintptr(unsafe.Pointer(x)) + o
	q := (*[2]uint32)(add)
	l := (*[1]uint32)(add)
	pairs([]way{
		{"reflect", func() unsafe.Pointer { return unsafe.Pointer(p) }},
		{"converted", func() unsafe.Pointer { return unsafe.Pointer(q) }},
		{"shorter", func() unsafe.Pointer { return unsafe.Pointer(l) }},
		{"moved", func() unsafe.Pointer { return add }},
		{"number", func() unsafe.Pointer { return unsafe.Pointer(num) }},
		{"UnsafePointer", func() unsafe.Pointer { return v.Addr().UnsafePointer() }},
		{"UnsafeAddr", func() unsafe.Pointer { return unsafe.Pointer(v.UnsafeAddr()) }},
		{"first of reflect's", func() unsafe.Pointer { return unsafe.Pointer(&p[0]) }},
		{"first of converted", func() unsafe.Pointer { return unsafe.Pointer(&q[0]) }},
		{"Index(0)", func() unsafe.Pointer { return v.Index(0).Addr().UnsafePointer() }},
		{"Index(0) as pointer", func() unsafe.Pointer { return unsafe.Pointer(v.Index(0).Addr().Interface().(*uint32)) }},
		{"element", func() unsafe.Pointer { return unsafe.Pointer((*uint32)(add)) }},
		{"number as element", func() unsafe.Pointer { return unsafe.Pointer((*uint32)(unsafe.Pointer(num))) }},
		{"number as bytes", func() unsafe.Pointer { return unsafe.Pointer((*[1]byte)(unsafe.Pointer(num))) }},
	})
	try("typed", func() {
		n := (*[2]uint32)(unsafe.Pointer(num))
		a, b := *n, n[0]
		n[0]++
		c := p[0] - b
		n[0]--
		check("typed", p == q, map[*[2]uint32]int{p: 1}[q] == 1, any(p) == any(q), p == n, q == n, any(p) == any(n), map[any]int{n: 1}[p] == 1,
			map[*[2]uint32]int{p: 1}[n] == 1, a == *p, same(b, p[0]), c == 1, len(n) == 2)
	})
	try("last element", func() {
		n := (*[2]uint32)(unsafe.Pointer(num))
		e := unsafe.Add(add, 1*unsafe.Sizeof(q[0]))
		check("last element", &p[1] == &q[1], &n[1] == &p[1], &p[:][1] == &q[1], unsafe.Pointer(&q[1]) == e, unsafe.Pointer(&p[1]) == e, &p[0] != &q[1])
	})
	try("store", func() {
		q[1] = 7
		p[0] = 8
		l[0]++
		*(*uint32)(unsafe.Pointer(num))++
		fmt.Println(name, answers, unlike, v.Interface(), *p, *q, *l, p[:], q[:])
	})
}

func bytes5(name string, x *U, v reflect.Value, o uintptr) {
	answers, unlike = 0, 0
	p := v.Addr().Interface().(*[5]byte)
	add := unsafe.Add(unsafe.Pointer(x), o)
	num := uintptr(unsafe.Pointer(x)) + o
	q := (*[5]byte)(add)
	l := (*[4]byte)(add)
	pairs([]way{
		{"reflect", func() unsafe.Pointer { return unsafe.Pointer(p) }},
		{"converted", func() unsafe.Pointer { return unsafe.Pointer(q) }},
		{"shorter", func() unsafe.Pointer { return unsafe.Pointer(l) }},
		{"moved", func() unsafe.Pointer { return add }},
		{"number", func() unsafe.Pointer { return unsafe.Pointer(num) }},
		{"UnsafePointer", func() unsafe.Pointer { return v.Addr().UnsafePointer() }},
		{"UnsafeAddr", func() unsafe.Pointer { return unsafe.Pointer(v.UnsafeAddr()) }},
		{"first of reflect's", func() unsafe.Pointer { return unsafe.Pointer(&p[0]) }},
		{"first of converted", func() unsafe.Pointer { return unsafe.Pointer(&q[0]) }},
		{"Index(0)", func() unsafe.Pointer { return v.Index(0).Addr().UnsafePointer() }},
		{"Index(0) as pointer", func() unsafe.Pointer { return unsafe.Pointer(v.Index(0).Addr().Interface().(*byte)) }},
		{"element", func() unsafe.Pointer { return unsafe.Pointer((*byte)(add)) }},
		{"number as element", func() unsafe.Pointer { return unsafe.Pointer((*byte)(unsafe.Pointer(num))) }},
		{"number as bytes", func() unsafe.Pointer { return unsafe.Pointer((*[1]byte)(unsafe.Pointer(num))) }},
	})
	try("typed", func() {
		n := (*[5]byte)(unsafe.Pointer(num))
		a, b := *n, n[0]
		n[0]++
		c := p[0] - b
		n[0]--
		check("typed", p == q, map[*[5]byte]int{p: 1}[q] == 1, any(p) == any(q), p == n, q == n, any(p) == any(n), map[any]int{n: 1}[p] == 1,
			map[*[5]byte]int{p: 1}[n] == 1, a == *p, same(b, p[0]), c == 1, len(n) == 5)
	})
	try("last element", func() {
		n := (*[5]byte)(unsafe.Pointer(num))
		e := unsafe.Add(add, 4*unsafe.Sizeof(q[0]))
		check("last element", &p[4] == &q[4], &n[4] == &p[4], &p[:][4] == &q[4], unsafe.Pointer(&q[4]) == e, unsafe.Pointer(&p[4]) == e, &p[0] != &q[4])
	})
	try("store", func() {
		q[4] = 7
		p[0] = 8
		l[0]++
		*(*byte)(unsafe.Pointer(num))++
		fmt.Println(name, answers, unlike, v.Interface(), *p, *q, *l, p[:], q[:])
	})
}

func all(root string, x *U) {
	var u U
	r := reflect.ValueOf(x).Elem()
	words(root+" Arr[0].C", x, r.FieldByName("Arr").Index(0).FieldByName("C"), unsafe.Offsetof(u.Arr)+unsafe.Offsetof(u.Arr[0].C))
	words(root+" Arr[1].C", x, r.FieldByName("Arr").Index(1).FieldByName("C"), unsafe.Offsetof(u.Arr)+unsafe.Sizeof(u.Arr[0])+unsafe.Offsetof(u.Arr[1].C))
	words(root+" N[0].C", x, r.FieldByName("N").Index(0).FieldByName("C"), unsafe.Offsetof(u.N)+unsafe.Offsetof(u.N[0].C))
	words(root+" N[1].C", x, r.FieldByName("N").Index(1).FieldByName("C"), unsafe.Offsetof(u.N)+unsafe.Sizeof(u.N[0])+unsafe.Offsetof(u.N[1].C))
	keys(root+" Vp[0].K", x, r.FieldByName("Vp").Index(0).FieldByName("K"), unsafe.Offsetof(u.Vp)+unsafe.Offsetof(u.Vp[0].K))
	shorts(root+" Vp[0].D", x, r.FieldByName("Vp").Index(0).FieldByName("D"), unsafe.Offsetof(u.Vp)+unsafe.Offsetof(u.Vp[0].D))
	keys(root+" Vp[1].K", x, r.FieldByName("Vp").Index(1).FieldByName("K"), unsafe.Offsetof(u.Vp)+unsafe.Sizeof(u.Vp[0])+unsafe.Offsetof(u.Vp[1].K))
	shorts(root+" Vp[1].D", x, r.FieldByName("Vp").Index(1).FieldByName("D"), unsafe.Offsetof(u.Vp)+unsafe.Sizeof(u.Vp[0])+unsafe.Offsetof(u.Vp[1].D))
	keys(root+" Vn[0].K", x, r.FieldByName("Vn").Index(0).FieldByName("K"), unsafe.Offsetof(u.Vn)+unsafe.Offsetof(u.Vn[0].K))
	shorts(root+" Vn[0].D", x, r.FieldByName("Vn").Index(0).FieldByName("D"), unsafe.Offsetof(u.Vn)+unsafe.Offsetof(u.Vn[0].D))
	keys(root+" Vn[2].K", x, r.FieldByName("Vn").Index(2).FieldByName("K"), unsafe.Offsetof(u.Vn)+2*unsafe.Sizeof(u.Vn[0])+unsafe.Offsetof(u.Vn[2].K))
	shorts(root+" Vn[2].D", x, r.FieldByName("Vn").Index(2).FieldByName("D"), unsafe.Offsetof(u.Vn)+2*unsafe.Sizeof(u.Vn[0])+unsafe.Offsetof(u.Vn[2].D))
	keys(root+" Ws[0].V.K", x, r.FieldByName("Ws").Index(0).FieldByName("V").FieldByName("K"), unsafe.Offsetof(u.Ws)+unsafe.Offsetof(u.Ws[0].V)+unsafe.Offsetof(u.Ws[0].V.K))
	shorts(root+" Ws[0].V.D", x, r.FieldByName("Ws").Index(0).FieldByName("V").FieldByName("D"), unsafe.Offsetof(u.Ws)+unsafe.Offsetof(u.Ws[0].V)+unsafe.Offsetof(u.Ws[0].V.D))
	halves(root+" Ws[0].E", x, r.FieldByName("Ws").Index(0).FieldByName("E"), unsafe.Offsetof(u.Ws)+unsafe.Offsetof(u.Ws[0].E))
	keys(root+" Ws[1].V.K", x, r.FieldByName("Ws").Index(1).FieldByName("V").FieldByName("K"), unsafe.Offsetof(u.Ws)+unsafe.Sizeof(u.Ws[0])+unsafe.Offsetof(u.Ws[1].V)+unsafe.Offsetof(u.Ws[1].V.K))
	shorts(root+" Ws[1].V.D", x, r.FieldByName("Ws").Index(1).FieldByName("V").FieldByName("D"), unsafe.Offsetof(u.Ws)+unsafe.Sizeof(u.Ws[0])+unsafe.Offsetof(u.Ws[1].V)+unsafe.Offsetof(u.Ws[1].V.D))
	halves(root+" Ws[1].E", x, r.FieldByName("Ws").Index(1).FieldByName("E"), unsafe.Offsetof(u.Ws)+unsafe.Sizeof(u.Ws[0])+unsafe.Offsetof(u.Ws[1].E))
	bytes5(root+" Q", x, r.FieldByName("Q"), unsafe.Offsetof(u.Q))
	fmt.Println(root, *x)
}

func main() {
	all("new", new(U))
	var u U
	all("variable", &u)
	s := make([]U, 2)
	all("slice", &s[1])
	a := new([2]U)
	all("array", &a[1])
	n := unsafe.Sizeof(u)
	b := make([]byte, n)
	all("over bytes", (*U)(unsafe.Pointer(&b[0])))
	c := make([]byte, 3*n)
	all("inside bytes", (*U)(unsafe.Pointer(&c[n])))
	w := make([]uint64, n/8+1)
	all("over words", (*U)(unsafe.Pointer(&w[0])))
	fmt.Println(b[8:24], w[1:3])
}
