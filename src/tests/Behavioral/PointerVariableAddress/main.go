package main

import (
	"fmt"
	"unsafe"
)

// `*(**T)(unsafe.Pointer(&p))` with p an unsafe.Pointer: the pointer in p, read and stored under another type. A json decoder
// writes every value it decodes so, `**(**T)(unsafe.Pointer(&p)) = v`.

type rec struct {
	a int
	s string
}

type holder struct {
	name string
	p    unsafe.Pointer
}

func setInt(p unsafe.Pointer, v int)             { **(**int)(unsafe.Pointer(&p)) = v }
func setString(p unsafe.Pointer, v string)       { **(**string)(unsafe.Pointer(&p)) = v }
func setBool(p unsafe.Pointer, v bool)           { **(**bool)(unsafe.Pointer(&p)) = v }
func setAny(p unsafe.Pointer, v any)             { **(**any)(unsafe.Pointer(&p)) = v }
func setWord(p unsafe.Pointer, v unsafe.Pointer) { **(**unsafe.Pointer)(unsafe.Pointer(&p)) = v }
func clearWord(p unsafe.Pointer)                 { **(**unsafe.Pointer)(unsafe.Pointer(&p)) = nil }
func getInt(p unsafe.Pointer) int                { return **(**int)(unsafe.Pointer(&p)) }
func getString(p unsafe.Pointer) string          { return **(**string)(unsafe.Pointer(&p)) }
func getRec(p unsafe.Pointer) *rec               { return *(**rec)(unsafe.Pointer(&p)) }

func main() {
	var (
		i  int
		s  string
		b  bool
		a  any
		q  *rec
		m  map[string]int
		r  = rec{7, "seven"}
		m2 = map[string]int{"k": 3}
	)

	setInt(unsafe.Pointer(&i), 5)
	setString(unsafe.Pointer(&s), "five")
	setBool(unsafe.Pointer(&b), true)
	setAny(unsafe.Pointer(&a), 5.5)
	fmt.Println(i, s, b, a)

	// One word: a pointer, and a map by its word.
	setWord(unsafe.Pointer(&q), unsafe.Pointer(&r))
	setWord(unsafe.Pointer(&m), *(*unsafe.Pointer)(unsafe.Pointer(&m2)))
	fmt.Println(q.s, q == &r, m["k"])
	clearWord(unsafe.Pointer(&q))
	clearWord(unsafe.Pointer(&m))
	setAny(unsafe.Pointer(&a), nil)
	fmt.Println(q == nil, m == nil, a == nil)

	fmt.Println(getInt(unsafe.Pointer(&i)), getString(unsafe.Pointer(&s)), getRec(unsafe.Pointer(&r)).a)

	// A field through it, and an operator.
	p := unsafe.Pointer(&r)
	(*(**rec)(unsafe.Pointer(&p))).a++
	(*(**rec)(unsafe.Pointer(&p))).s += "!"
	fmt.Println(r)

	// A field that holds the pointer.
	h := &holder{"h", unsafe.Pointer(&r)}
	fmt.Println((*(**rec)(unsafe.Pointer(&h.p))).s)

	// Stored in the variable itself, alone, beside another and nil.
	*(**rec)(unsafe.Pointer(&h.p)) = &rec{1, "one"}
	fmt.Println((*rec)(h.p).s)
	n := 0
	n, *(**rec)(unsafe.Pointer(&h.p)) = 2, &rec{2, "two"}
	fmt.Println(n, (*rec)(h.p).s)
	*(**rec)(unsafe.Pointer(&h.p)) = nil
	fmt.Println(h.p == nil)
	(*(**int)(unsafe.Pointer(&h.p))) = &i
	fmt.Println(*(*int)(h.p))
}
