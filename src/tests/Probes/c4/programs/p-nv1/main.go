package main

import (
	"fmt"
	"unsafe"
)

type S struct{ a [3]string }

var pk [3]string

func eq(x, y any) bool { return x == y }
func mk() *[2]string {
	s := [3]string{"a", "b", "c"}
	return (*[2]string)(unsafe.Pointer(&s))
}
func main() {
	s := [3]string{"a", "b", "c"}
	p := (*[2]string)(unsafe.Pointer(&s))
	fmt.Println("local", any(p) == any(&s), len(p[:]), len(p), len(*p))
	*p = [2]string{"x", "y"}
	fmt.Println(s)
	g := [2][4]int{{1}, {2}}
	fmt.Println(g)
	func() {
		defer func() { fmt.Println("inner", recover() != nil) }()
		q := (*[2][2]int)(unsafe.Pointer(&g))
		fmt.Println(eq(q, &g), len(q[:]))
	}()
	func() {
		defer func() { fmt.Println("outer", recover() != nil) }()
		r := (*[1][4]int)(unsafe.Pointer(&g))
		fmt.Println(eq(r, &g), len(r[:]))
	}()
	k := (*[2]string)(unsafe.Pointer(&pk))
	fmt.Println("pkg", eq(k, &pk), len(k[:]))
	*k = [2]string{"1", "2"}
	v := &S{[3]string{"1", "2", "3"}}
	f := (*[2]string)(unsafe.Pointer(&v.a))
	fmt.Println("field", eq(f, &v.a), len(f[:]))
	*f = [2]string{"u"}
	fmt.Println(v.a)
	sl := []string{"1", "2", "3", "4"}
	h := (*[3]string)(unsafe.Pointer(&sl[0]))
	fmt.Println("slice", eq(h, (*[4]string)(sl)), len(h[:]))
	*h = [3]string{"u"}
	fmt.Println(sl)
	ps := [3]*int{new(int), new(int), new(int)}
	pp := (*[2]*int)(unsafe.Pointer(&ps))
	fmt.Println("ptrs", eq(pp, &ps), len(pp[:]))
	*pp = [2]*int{}
	fmt.Println(ps[0] == nil, ps[2] == nil)
	fmt.Println(len(mk()[:]))
	up := unsafe.Pointer(&s)
	w := (*[2]string)(up)
	fmt.Println("up", eq(w, &s), len(w[:]))
	*w = [2]string{}
	fmt.Println(s)
}
