package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type strip [3]float32
type sheet [2]strip
type cube [2][2][3]int16
type onlyNamed struct {
	N int64
	G sheet
}
type three struct {
	N int64
	C cube
	D [2][2][2]uint32
	E [2]sheet
}

func look(name string, p any) {
	v := reflect.ValueOf(p).Elem()
	try(name+" print", func() { fmt.Println(v.Interface()) })
	try(name+" print pointer", func() { fmt.Println(p) })
	for i := 1; i < v.NumField(); i++ {
		f := v.Field(i)
		n := name + " " + v.Type().Field(i).Name
		try(n+" value", func() { fmt.Println(f.Len(), f.Type(), f.Interface()) })
		try(n+" addr", func() {
			a := f.Addr()
			fmt.Println(a.Type(), a.Elem().Interface(), a.UnsafePointer() == unsafe.Add(reflect.ValueOf(p).UnsafePointer(), v.Type().Field(i).Offset))
			fmt.Printf("%T %v\n", a.Interface(), a.Interface())
		})
		try(n+" index", func() { fmt.Println(f.Index(1).Interface(), f.Index(1).Type(), f.Index(1).Addr().Interface()) })
		try(n+" index 2", func() { fmt.Println(f.Index(1).Index(1).Interface(), f.Index(1).Index(1).Addr().Type()) })
		try(n+" slice", func() { s := f.Slice(0, 2); fmt.Println(s.Len(), s.Type(), s.Interface()) })
		try(n+" new", func() { w := reflect.New(f.Type()); w.Elem().Set(f); fmt.Println(w.Elem().Interface(), w.Type()) })
		try(n+" new middle", func() {
			w := reflect.New(f.Index(0).Type())
			w.Elem().Set(f.Index(1))
			fmt.Println(w.Elem().Interface(), w.Type())
		})
		try(n+" zero", func() { fmt.Println(reflect.Zero(f.Type()).Interface()) })
		try(n+" copy", func() {
			w := f.Interface()
			f.SetZero()
			fmt.Println(f.Interface(), w)
			f.Set(reflect.ValueOf(w))
			fmt.Println(f.Interface())
		})
		try(n+" equal", func() { fmt.Println(reflect.DeepEqual(f.Interface(), f.Interface()), f.Comparable(), f.Equal(f)) })
	}
}

func converted(name string, x *onlyNamed, over bool) {
	a := reflect.ValueOf(x).Elem().Field(1).Addr()
	g := a.Interface().(*sheet)
	try(name+" conv", func() {
		r := (*[2]strip)(g)
		r2 := (*[2]strip)(a.Interface().(*sheet))
		fmt.Println(r == r2, *r, *g, (*sheet)(r) == g, unsafe.Pointer(r) == unsafe.Pointer(g), map[*[2]strip]int{r: 1}[r2], map[*sheet]int{g: 1}[(*sheet)(r2)])
		r[1][1] = 9
		g[0] = strip{5, 6, 7}
		fmt.Println(*x, *r, *g, r[1], &r[1] == &g[1], &g[1] == &r2[1], &g[1][2] == &r[1][2])
	})
	if over {
		try(name+" moved", func() {
			q := (*sheet)(unsafe.Add(unsafe.Pointer(x), 8))
			fmt.Println(q == g, unsafe.Pointer(q) == unsafe.Pointer(g), *q, map[*sheet]int{g: 1}[q])
			q[1][0] = 3
			fmt.Println(*g, x.N)
		})
	}
	try(name+" row", func() {
		w := (*strip)(unsafe.Add(unsafe.Pointer(x), 20))
		fmt.Println(w == &g[1], unsafe.Pointer(w) == unsafe.Pointer(&g[1]), *w, unsafe.Add(unsafe.Pointer(g), 12) == unsafe.Pointer(w))
		s := g[:]
		fmt.Println(len(s), &s[1] == w, s)
		fmt.Println(&s[1] == &g[1], &g[:][1] == &g[1], &s[1][0] == &w[0], unsafe.Pointer(&s[1]) == unsafe.Pointer(w), &s[1:][0] == w, any(&s[1]) == any(w), &s[0] == w)
		t := s[1:]
		t[0][2] = 8
		e := &t[0]
		e[1] = 7
		fmt.Println(*w, *x, &t[0] == &s[1], uintptr(unsafe.Pointer(e))-uintptr(unsafe.Pointer(x)), *(*float32)(unsafe.Add(unsafe.Pointer(e), 4)))
	})
	try(name+" first", func() {
		f := (*float32)(unsafe.Pointer(g))
		fmt.Println(*f, f == &g[0][0], uintptr(unsafe.Pointer(g))-uintptr(unsafe.Pointer(x)))
	})
}

type plain struct {
	N int64
	G [2][3]float32
}

func unnamed(name string, x *plain) {
	a := reflect.ValueOf(x).Elem().Field(1).Addr()
	g := a.Interface().(*[2][3]float32)
	try(name+" moved", func() {
		q := (*[2][3]float32)(unsafe.Add(unsafe.Pointer(x), 8))
		fmt.Println(q == g, unsafe.Pointer(q) == unsafe.Pointer(g), *q, map[*[2][3]float32]int{g: 1}[q])
		q[1][0] = 3
		fmt.Println(*g, x.N)
	})
	try(name+" row", func() {
		w := (*[3]float32)(unsafe.Add(unsafe.Pointer(x), 20))
		fmt.Println(w == &g[1], unsafe.Pointer(w) == unsafe.Pointer(&g[1]), *w, unsafe.Add(unsafe.Pointer(g), 12) == unsafe.Pointer(w))
		s := g[:]
		fmt.Println(len(s), &s[1] == w, s)
		fmt.Println(&s[1] == &g[1], &g[:][1] == &g[1], &s[1][0] == &w[0], unsafe.Pointer(&s[1]) == unsafe.Pointer(w), &s[1:][0] == w, any(&s[1]) == any(w), &s[0] == w)
		t := s[1:]
		t[0][2] = 8
		e := &t[0]
		e[1] = 7
		fmt.Println(*w, *x, &t[0] == &s[1], uintptr(unsafe.Pointer(e))-uintptr(unsafe.Pointer(x)), *(*float32)(unsafe.Add(unsafe.Pointer(e), 4)))
	})
	try(name+" first", func() {
		f := (*float32)(unsafe.Pointer(g))
		fmt.Println(*f, f == &g[0][0], uintptr(unsafe.Pointer(g))-uintptr(unsafe.Pointer(x)))
	})
}

// named has an array of arrays whose type has a name, or whose rows have one, over a slice's elements and in a variable: its value, a copy
// of it, its parts, the two types of pointer to it, and a row that is found by a slice of it and by a step from the struct.
func named() {
	b := make([]float32, 16)
	for i := range b {
		b[i] = float32(i) / 2
	}
	look("over floats", (*onlyNamed)(unsafe.Pointer(&b[0])))
	look("own", new(onlyNamed))
	converted("over floats", (*onlyNamed)(unsafe.Pointer(&b[0])), true)
	converted("own", new(onlyNamed), false)
	c := make([]float32, 16)
	unnamed("plain over floats", (*plain)(unsafe.Pointer(&c[0])))
	unnamed("plain own", new(plain))
	w := make([]uint32, 64)
	for i := range w {
		w[i] = uint32(i)
	}
	look("three", (*three)(unsafe.Pointer(&w[0])))
}
