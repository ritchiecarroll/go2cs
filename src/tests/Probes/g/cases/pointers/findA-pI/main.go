package main

import (
	"fmt"
	"unsafe"
)

type Buf [4]int

type st struct {
	arr [4]int
	k   int
}

func main() {
	var a [4]int
	s := []int{10, 20, 30, 40, 50}
	p := (*[4]int)(s)
	q := (*[4]int)(s)
	w := (*[4]int)(s[1:])
	fmt.Println("typed", p == q, p == w, (*[4]int)(a[:]) == &a, &a == &a)
	m := map[*[4]int]int{p: 1}
	_, ok := m[q]
	_, no := m[w]
	fmt.Println("map", ok, no)
	*p = [4]int{1, 2, 3, 4}
	_, ok = m[p]
	fmt.Println("map after a whole assignment", ok)
	b := (*Buf)(s)
	fmt.Println("defined", b == (*Buf)(s), (*[4]int)(b) == p)
	fmt.Println("unsafe", unsafe.Pointer(&a) == unsafe.Pointer(&a[0]), unsafe.Pointer(w) == unsafe.Pointer(&s[1]), unsafe.Pointer(p) == unsafe.Pointer(&s[0]), unsafe.Pointer(w) == unsafe.Pointer(&s[0]))
	um := map[unsafe.Pointer]int{unsafe.Pointer(&a): 1}
	_, ok = um[unsafe.Pointer(&a[0])]
	fmt.Println("unsafe map", ok)
	x := st{}
	fmt.Println("field", (*[4]int)(x.arr[:]) == &x.arr, unsafe.Pointer(&x) == unsafe.Pointer(&x.arr), unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0]))
	var g [2][4]int
	fmt.Println("element", (*[4]int)(g[1][:]) == &g[1], unsafe.Pointer(&g) == unsafe.Pointer(&g[0]), unsafe.Pointer(&g[1]) == unsafe.Pointer(&g[1][0]))
	str := []string{"a", "b", "c"}
	sw := (*[2]string)(str[1:])
	fmt.Println("string", unsafe.Pointer(sw) == unsafe.Pointer(&str[1]), uintptr(unsafe.Pointer(sw)) == uintptr(unsafe.Pointer(&str[1])), sw == (*[2]string)(str[1:]))
	fmt.Println("string through a number", *(*string)(unsafe.Pointer(uintptr(unsafe.Pointer(sw)))))
}
