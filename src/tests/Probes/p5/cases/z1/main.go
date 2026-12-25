package main

import (
	"errors"
	"fmt"
	"unsafe"
)

type T struct{ A, B int }

func isNilValue(i interface{}) bool { return (*[2]uintptr)(unsafe.Pointer(&i))[1] == 0 }

func words(i interface{}) [2]uintptr { return *(*[2]uintptr)(unsafe.Pointer(&i)) }

func errWords(e error) bool { return (*[2]uintptr)(unsafe.Pointer(&e))[1] == 0 }

func main() {
	var p *T
	var m map[string]int
	var c chan int
	var f func()
	var e error
	var s []int
	x := 5
	for _, v := range []any{nil, p, &T{1, 2}, m, map[string]int{}, c, make(chan int), f, func() {}, e, errors.New("x"), s, []int{1}, 0, x, "", "s", 0.0, T{}, &x, unsafe.Pointer(nil), unsafe.Pointer(&x), (*error)(nil), false, struct{}{}, [0]int{}, [1]*int{}, struct{ p *int }{}} {
		w := words(v)
		fmt.Printf("%T %v %v %v\n", v, isNilValue(v), w[0] == 0, w[1] == 0)
	}
	fmt.Println(errWords(nil), errWords(errors.New("a")))
	a, b := words(1), words(2)
	fmt.Println(a[0] == b[0], words("s")[0] == a[0], words(&x)[1] == uintptr(unsafe.Pointer(&x)))
	var i any = &x
	h := (*[2]uintptr)(unsafe.Pointer(&i))
	i = nil
	fmt.Println(h[0], h[1], len(h))
	i = p
	fmt.Println(h[0] != 0, h[1])
	for n, w := range h {
		fmt.Println(n, w == 0)
	}
	q := (*[2]unsafe.Pointer)(unsafe.Pointer(&i))
	i = &x
	fmt.Println(q[1] == unsafe.Pointer(&x), *(*int)(q[1]), q[0] != nil)
}
