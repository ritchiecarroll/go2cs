package main

import (
	"fmt"
	"unsafe"
)

type four [4]int
type hold struct {
	n   int
	arr [4]int
}

func sum(p *[2]int) (n int) {
	for _, x := range p {
		n += x
	}
	return n
}

func set(p *[4]byte) { *p = [4]byte{1, 1, 1, 1} }

func get(b *[16]byte) *[4]byte { return (*[4]byte)(unsafe.Pointer(b)) }

func main() {
	a := [4]int{1, 2, 3, 4}
	p := (*[2]int)(unsafe.Pointer(&a))
	fmt.Println("slice", len(p), len(p[:]), cap(p[:]), p[:])
	fmt.Println("range", sum(p))
	fmt.Println("value", *p, *p == [2]int{1, 2})
	c := *p
	c[1] = 9
	fmt.Println("copy", c, a)
	p[1] = 7
	*p = [2]int{5, 6}
	fmt.Println("store", a)
	fmt.Println("append", append(p[:], 0), a)
	h := hold{arr: [4]int{1, 2, 3, 4}}
	q := (*[3]int)(unsafe.Pointer(&h.arr))
	fmt.Println("field", q[:], *q)
	r := (*[2]int)(unsafe.Pointer(&a[1]))
	fmt.Println("element", r[:], *r)
	f := four{1, 2, 3, 4}
	u := (*[2]int)(unsafe.Pointer(&f))
	fmt.Println("from defined", u[:])
	s := []int{1, 2, 3, 4}
	w := (*[2]int)(unsafe.Pointer((*[4]int)(s)))
	fmt.Println("window", w[:], *w)
	g := [2][4]int{{1, 2, 3, 4}, {5, 6, 7, 8}}
	x := (*[2]int)(unsafe.Pointer(&g[1]))
	fmt.Println("row", x[:], *x)
	fmt.Println("identity", unsafe.Pointer(p) == unsafe.Pointer(&a), &p[0] == &a[0], any(p) == any(&a))
	b := [16]byte{1, 2, 3, 4, 5, 6, 7, 8}
	fmt.Println("direct", (*[4]byte)(unsafe.Pointer(&b))[:], *(*[4]byte)(unsafe.Pointer(&b)))
	*(*[4]byte)(unsafe.Pointer(&b)) = [4]byte{9, 9, 9, 9}
	fmt.Println("direct store", b)
	*(*[2]byte)(unsafe.Pointer(&b[4])) = [2]byte{8, 8}
	fmt.Println("element store", b)
	set((*[4]byte)(unsafe.Pointer(&b)))
	fmt.Println("argument", b)
	fmt.Println("result", len(get(&b)[:]), *get(&b))
	n := (*[4]int)(unsafe.Pointer((*[2]int)(s)))
	n[3] = 44
	fmt.Println("wider", n[:], s)
	copy((*[2]int)(unsafe.Pointer(&a))[:], []int{70, 71, 72, 73})
	fmt.Println("copy to", a)
	m := map[string]*[2]int{"k": (*[2]int)(unsafe.Pointer(&a))}
	*m["k"] = [2]int{1, 1}
	fmt.Println("in a map", a)
	st := []string{"a", "b", "c"}
	y := (*[2]string)(unsafe.Pointer((*[3]string)(st)))
	fmt.Println("strings", y[:], *y)
	fmt.Printf("%T %T\n", p, *p)
}
