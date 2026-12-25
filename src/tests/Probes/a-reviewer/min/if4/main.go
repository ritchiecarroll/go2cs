// The data word of an interface that holds a pointer-shaped value, loaded and compared; elements stepped to from the
// first one, where the elements are pointers, maps and arrays.
package main

import (
	"fmt"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}
type pt struct{ x, y int }
type one struct{ P *pt }
type two struct {
	P *pt
	n int
}

func typeWord(i any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&i)).rtype }
func dataWord(i any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&i)).data }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	q := &pt{1, 2}
	try("01", func() {
		var i any = one{q}
		d := dataWord(i)
		loaded := *(*unsafe.Pointer)(unsafe.Pointer(&d))
		fmt.Println("01 a struct of one pointer", d == unsafe.Pointer(q), (*pt)(d).y, loaded == d, (*pt)(loaded) == q, dataWord(i) == dataWord(i))
		dp := &d
		fmt.Println("01 through a kept pointer", *dp == d, *dp == unsafe.Pointer(q), *(*unsafe.Pointer)(unsafe.Pointer(dp)) == *dp)
	})
	try("02", func() {
		var i any = [1]*pt{q}
		d := dataWord(i)
		loaded := *(*unsafe.Pointer)(unsafe.Pointer(&d))
		fmt.Println("02 an array of one pointer", d == unsafe.Pointer(q), loaded == d, (*pt)(loaded).x)
	})
	try("03", func() {
		var i any = two{q, 5}
		d := dataWord(i)
		loaded := *(*unsafe.Pointer)(unsafe.Pointer(&d))
		fmt.Println("03 a struct of a pointer and an int", d == unsafe.Pointer(q), loaded == d, (*two)(d).n, (*two)(loaded).P == q)
	})
	try("04", func() {
		m := map[string]int{"a": 1}
		var i any = m
		var j any = q
		fmt.Println("04 a map and a pointer", dataWord(i) == *(*unsafe.Pointer)(unsafe.Pointer(&m)), dataWord(j) == unsafe.Pointer(q), dataWord(i) == dataWord(any(m)))
	})
	try("05", func() {
		var i any = one{&pt{9, 9}}
		e := (*eface)(unsafe.Pointer(&i))
		e.data = unsafe.Pointer(q)
		fmt.Println("05 the data word stored where the value is one pointer", i.(one).P == q, i.(one).P.y)
	})
	try("06", func() {
		s := []*pt{{1, 1}, {2, 2}, {3, 3}}
		base := unsafe.Pointer(&s[0])
		sum := 0
		for k := range s {
			p := *(*unsafe.Pointer)(unsafe.Add(base, uintptr(k)*unsafe.Sizeof(s[0])))
			sum += (*pt)(p).x
			if (*pt)(p) != s[k] {
				sum += 1000
			}
		}
		ms := []map[string]int{{"a": 1}, {"a": 2}, nil}
		mb := unsafe.Pointer(&ms[0])
		p1 := *(*unsafe.Pointer)(unsafe.Add(mb, unsafe.Sizeof(ms[0])))
		p2 := *(*unsafe.Pointer)(unsafe.Add(mb, 2*unsafe.Sizeof(ms[0])))
		fmt.Println("06 elements that are pointers and maps", sum, p1 == *(*unsafe.Pointer)(unsafe.Pointer(&ms[1])), p1 != nil, p2 == nil)
	})
	try("07", func() {
		s := make([][4]int, 3)
		for k := range s {
			for j := range s[k] {
				s[k][j] = k*10 + j
			}
		}
		base := unsafe.Pointer(&s[0])
		a := *(*int)(unsafe.Add(base, 5*8))
		b := (*[4]int)(unsafe.Add(base, 2*unsafe.Sizeof(s[0])))
		*(*int)(unsafe.Add(base, 11*8)) = 99
		fmt.Println("07 a slice of arrays of ints", a, b[1], s[2][3], b == &s[2], (*int)(unsafe.Add(base, 4*8)) == &s[1][0])
	})
	try("08", func() {
		s := make([][2]*pt, 3)
		for k := range s {
			s[k] = [2]*pt{{k, 0}, {k, 1}}
		}
		base := unsafe.Pointer(&s[0])
		e1 := (*[2]*pt)(unsafe.Add(base, unsafe.Sizeof(s[0])))
		p := *(**pt)(unsafe.Add(base, 2*unsafe.Sizeof(s[0])+8))
		w := *(*unsafe.Pointer)(unsafe.Add(base, unsafe.Sizeof(s[0])+8))
		fmt.Println("08 a slice of arrays of pointers", e1[1].x, e1[1].y, e1 == &s[1], p == s[2][1], (*pt)(w) == s[1][1])
	})
	try("09", func() {
		var m [3][4]int
		for k := range m {
			for j := range m[k] {
				m[k][j] = k*10 + j
			}
		}
		fmt.Println("09 a matrix walked flat", *(*int)(unsafe.Add(unsafe.Pointer(&m[0][0]), 3*8)), *(*int)(unsafe.Add(unsafe.Pointer(&m[0]), 6*8)))
	})
}
