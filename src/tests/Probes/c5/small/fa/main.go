package main

import (
	"fmt"
	"unsafe"
)

type C struct{ n int }
type PT *int

func do(f func()) int { f(); return 1 }

func views() {
	s := [3]string{"a", "b", "c"}
	p := (*[2]string)(unsafe.Pointer(&s))
	fmt.Println(len(p), any(p) == any(&s))
	*p = [2]string{"x", "y"}
	fmt.Println(s)
}

func main() {
	var i int
	switch v := func() any { i = 2; return C{i} }().(type) {
	case C:
		fmt.Println(v.n, i)
	}
	x := 1
	if x := do(func() { x = 5 }); x > 0 {
	}
	fmt.Println(x)
	var v any = [3]int{1, 2, 3}
	_, ok := v.([4]int)
	fmt.Println(ok)
	v = func() error { return nil }
	_, ok = v.(func() any)
	fmt.Println(ok)
	fmt.Printf("%T\n", v)
	views()
}
