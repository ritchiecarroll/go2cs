package main

import (
	"fmt"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", fmt.Sprint(e)[:120])
		}
	}()
	f()
}

func main() {
	f := noescape
	m := map[string]int{"a": 3}
	p := *(*unsafe.Pointer)(unsafe.Pointer(&m))
	c := make(chan int, 1)
	pc := *(*unsafe.Pointer)(unsafe.Pointer(&c))
	n := 5
	q := &n
	pq := unsafe.Pointer(q)
	fn := func() int { return 6 }
	pf := *(*unsafe.Pointer)(unsafe.Pointer(&fn))
	try("map direct", func() { fmt.Println("map direct", (*(*map[string]int)(unsafe.Pointer(&p)))["a"]) })
	try("map inline", func() { fmt.Println("map inline", (*(*map[string]int)(noescape(unsafe.Pointer(&p))))["a"]) })
	try("map kept", func() { x := unsafe.Pointer(&p); fmt.Println("map kept", (*(*map[string]int)(x))["a"]) })
	try("map number", func() { fmt.Println("map number", (*(*map[string]int)(f(unsafe.Pointer(&p))))["a"]) })
	try("map store", func() { *(*map[string]int)(f(unsafe.Pointer(&p))) = nil; fmt.Println("map store", p == nil) })
	try("chan direct", func() { fmt.Println("chan direct", cap(*(*chan int)(unsafe.Pointer(&pc)))) })
	try("chan kept", func() { x := unsafe.Pointer(&pc); fmt.Println("chan kept", cap(*(*chan int)(x))) })
	try("chan number", func() { fmt.Println("chan number", cap(*(*chan int)(f(unsafe.Pointer(&pc))))) })
	try("ptr direct", func() { fmt.Println("ptr direct", **(**int)(unsafe.Pointer(&pq))) })
	try("ptr kept", func() { x := unsafe.Pointer(&pq); fmt.Println("ptr kept", **(**int)(x)) })
	try("ptr number", func() { fmt.Println("ptr number", **(**int)(f(unsafe.Pointer(&pq)))) })
	try("ptr store", func() { k := 8; *(**int)(f(unsafe.Pointer(&pq))) = &k; fmt.Println("ptr store", *(*int)(pq)) })
	try("func direct", func() { fmt.Println("func direct", (*(*func() int)(unsafe.Pointer(&pf)))()) })
	try("func kept", func() { x := unsafe.Pointer(&pf); fmt.Println("func kept", (*(*func() int)(x))()) })
	try("func number", func() { fmt.Println("func number", (*(*func() int)(f(unsafe.Pointer(&pf))))()) })
	try("*T as unsafe store", func() { k := 9; *(*unsafe.Pointer)(f(unsafe.Pointer(&q))) = unsafe.Pointer(&k); fmt.Println("*T as unsafe store", *q) })
	try("map as unsafe", func() { fmt.Println("map as unsafe", *(*unsafe.Pointer)(f(unsafe.Pointer(&m))) == *(*unsafe.Pointer)(unsafe.Pointer(&m))) })
	try("map as unsafe store", func() { *(*unsafe.Pointer)(f(unsafe.Pointer(&m))) = nil; fmt.Println("map as unsafe store", m == nil) })
	try("struct first ptr", func() { v := struct{ p, q *int }{p: q}; fmt.Println("struct first ptr", *(*int)(*(*unsafe.Pointer)(f(unsafe.Pointer(&v)))) == *q) })
	try("struct first ptr typed", func() { v := struct{ p, q *int }{p: q}; fmt.Println("struct first ptr typed", *(**int)(f(unsafe.Pointer(&v))) == q) })
}
