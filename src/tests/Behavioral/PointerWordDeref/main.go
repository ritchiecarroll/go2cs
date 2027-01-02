// A pointer read out of an unsafe.Pointer variable by the variable's own address, `**(**T)(unsafe.Pointer(&p)) = v`, is the
// conversion `*(*T)(p) = v` (pointerWordDeref.go). goccy/go-json's decoder writes every value that way.
package main

import (
	"fmt"
	"unsafe"
)

type rec struct {
	n int
	s string
	b bool
	a any
	m map[string]int
	q *int
	l []int
	i int32
}

func setBool(p unsafe.Pointer)             { **(**bool)(unsafe.Pointer(&p)) = true }
func setString(p unsafe.Pointer, s string) { **(**string)(unsafe.Pointer(&p)) = s }
func setAny(p unsafe.Pointer, a any)       { **(**any)(unsafe.Pointer(&p)) = a }
func setInt32(p unsafe.Pointer, i int32)   { **(**int32)(unsafe.Pointer(&p)) = i }
func getInt(p unsafe.Pointer) int          { return **(**int)(unsafe.Pointer(&p)) }
func getWord(p unsafe.Pointer) unsafe.Pointer {
	return **(**unsafe.Pointer)(unsafe.Pointer(&p))
}
func typed(p unsafe.Pointer) *string { return *(**string)(unsafe.Pointer(&p)) }

func setWord(p, w unsafe.Pointer) { **(**unsafe.Pointer)(unsafe.Pointer(&p)) = w }

func number(u uintptr) *int { return *(**int)(unsafe.Pointer(&u)) }

func main() {
	var r rec
	r.n = 9
	x := 5
	m := map[string]int{"a": 1}
	r.q = &x
	r.m = m
	base := unsafe.Pointer(&r)
	at := func(off uintptr) unsafe.Pointer { return unsafe.Pointer(uintptr(base) + off) }
	setBool(at(unsafe.Offsetof(r.b)))
	setString(at(unsafe.Offsetof(r.s)), "text")
	setAny(at(unsafe.Offsetof(r.a)), []any{1, "x"})
	setInt32(at(unsafe.Offsetof(r.i)), -7)
	fmt.Println(r.n, r.s, r.b, r.a, r.i)
	fmt.Println(getInt(base), getInt(unsafe.Pointer(&r.n)))
	fmt.Println(getWord(unsafe.Pointer(&r.q)) == unsafe.Pointer(&x), getWord(at(unsafe.Offsetof(r.m))) == *(*unsafe.Pointer)(unsafe.Pointer(&m)))
	*typed(at(unsafe.Offsetof(r.s))) += " more"
	fmt.Println(r.s)
	y := 6
	setWord(unsafe.Pointer(&r.q), unsafe.Pointer(&y))
	fmt.Println(*r.q)
	setWord(unsafe.Pointer(&r.q), nil)
	fmt.Println(r.q == nil)
	fmt.Println(*number(uintptr(unsafe.Pointer(&x))))
	keptNumbers()
	throughFunctions()
}
