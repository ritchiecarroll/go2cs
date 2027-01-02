// The address that comes out of a function, `*(**T)(at(p))`, may be a variable's, or a place in memory that holds no Go
// pointer. C code translated to Go keeps its structs, its lists and its tables of functions so (modernc.org/sqlite). The word
// there is a pointer's number or a func's, alone or as the one field of a struct.
package main

import (
	"fmt"
	"unsafe"
)

type leaf struct {
	a, b int32
	c    uintptr
}

type oneLeaf struct{ p *leaf }
type oneFunc struct{ f func(int) int }
type hook func(int) int
type leafPtr *leaf

type methods struct {
	n    int32
	open uintptr
}

// On the heap, so that the number of each stays its number: Go moves what lies on a stack that grows.
var heapLeaf, heapOther, heapThird *leaf
var heapMemory []uint64

type wordHolder struct{ w uintptr }
type wordOuter struct{ h wordHolder }

func at(p uintptr) unsafe.Pointer           { return unsafe.Pointer(p) }
func over(p *uintptr) unsafe.Pointer        { return unsafe.Pointer(p) }
func parameter(p uintptr) unsafe.Pointer    { return unsafe.Pointer(&p) }
func atGeneric[T any](p uintptr) *T         { return (*T)(unsafe.Pointer(p)) }
func (h *wordHolder) place() unsafe.Pointer { return unsafe.Pointer(&h.w) }

// Out of line: Go's compiler takes a store of a pointer and a load of a uintptr to be of two variables.
//
//go:noinline
func load(p *uintptr) uintptr { return *p }

func funcWord(f func(int) int) uintptr {
	return *(*uintptr)(unsafe.Pointer(&struct{ f func(int) int }{f}))
}

func double(a int) int { return 2 * a }
func triple(a int) int { return 3 * a }

func throughFunctions() {
	n := &leaf{a: 1, b: 2, c: 3}
	heapLeaf = n
	u := uintptr(unsafe.Pointer(n))

	try("through a function", func() {
		h := &wordHolder{u}
		fmt.Println((*(**leaf)(over(&u))).a, (*(**leaf)(parameter(u))).b, (*(**leaf)(h.place())).c, (*(*leafPtr)(over(&u))).a)
		fmt.Println((*oneLeaf)(over(&u)).p.b, (*(*oneLeaf)(parameter(u))).p == n)
	})
	try("numbers", func() {
		w := u
		p, q := (**leaf)(unsafe.Pointer(&w)), (**leaf)(over(&w))
		fmt.Println(uintptr(unsafe.Pointer(p)) == uintptr(unsafe.Pointer(&w)), uintptr(unsafe.Pointer(q)) == uintptr(unsafe.Pointer(&w)))
		fmt.Println(p == q, (*uintptr)(unsafe.Pointer(p)) == &w, *(*uintptr)(unsafe.Pointer(q)) == u)
		s := []uintptr{0, u, 0}
		r := (**leaf)(unsafe.Pointer(&s[1]))
		fmt.Println(uintptr(unsafe.Pointer(r)) == uintptr(unsafe.Pointer(&s[1])), r == (**leaf)(over(&s[1])), r == (**leaf)(over(&s[2])))
		fmt.Println(*(*uintptr)(unsafe.Add(unsafe.Pointer(r), 8)), (*(*[8]byte)(unsafe.Pointer(r)))[0] == byte(u))
	})
	try("funcs", func() {
		w := funcWord(double)
		fmt.Println((*(*func(int) int)(over(&w)))(5), (*(*hook)(parameter(w)))(6), (*oneFunc)(over(&w)).f(7))
		p := (*func(int) int)(over(&w))
		*p = triple
		fmt.Println(load(&w) == funcWord(triple), (*p)(5), (*(*func(int) int)(unsafe.Pointer(&struct{ uintptr }{load(&w)})))(6))
		*p = nil
		fmt.Println(load(&w), *p == nil)
		q := (*func(int) int)(unsafe.Pointer(&w))
		*q = double
		fmt.Println(load(&w) == funcWord(double), (*p)(8), p == q)
	})
	try("one-field stores", func() {
		var w uintptr
		(*oneLeaf)(over(&w)).p = n
		fmt.Println(load(&w) == u)
		heapOther = &leaf{b: 9}
		*(*oneLeaf)(over(&w)) = oneLeaf{heapOther}
		fmt.Println((*leaf)(unsafe.Pointer(load(&w))).b, load(&w) != u)
		w = 0
		s := (*oneFunc)(over(&w))
		s.f = triple
		fmt.Println(load(&w) == funcWord(triple), s.f(3))
		*s = oneFunc{double}
		fmt.Println(load(&w) == funcWord(double), s.f(3))
	})
	try("the struct of a field", func() {
		h, o := &wordHolder{u}, &wordOuter{wordHolder{u}}
		fmt.Println((*wordHolder)(unsafe.Pointer(&h.w)) == h, (*wordHolder)(h.place()) == h, (*uintptr)(unsafe.Pointer(h)) == &h.w)
		fmt.Println((*wordOuter)(unsafe.Pointer(&o.h.w)) == o, (*wordHolder)(unsafe.Pointer(&o.h.w)) == &o.h)
		fmt.Println((*wordHolder)(unsafe.Pointer((**leaf)(unsafe.Pointer(&h.w)))) == h)
		hs := []wordHolder{{1}, {2}}
		fmt.Println((*wordHolder)(unsafe.Pointer(&hs[1].w)) == &hs[1], (*wordHolder)(unsafe.Pointer(&hs[1].w)) == &hs[0])
		seen := map[*wordHolder]string{h: "h"}
		fmt.Println(seen[(*wordHolder)(unsafe.Pointer(&h.w))])
	})
	inMemory()
}

func inMemory() {
	memory := make([]uint64, 64)
	heapMemory = memory
	p := uintptr(unsafe.Pointer(&memory[0]))

	try("pointers in memory", func() {
		*(*leaf)(at(p)) = leaf{4, 5, 6}
		*(*uintptr)(at(p + 32)) = p
		l := *(**leaf)(at(p + 32))
		l.b++
		fmt.Println((*leaf)(at(p)).b, uintptr(unsafe.Pointer(l)) == p, (*(**leaf)(unsafe.Pointer(p + 32))).c, (*(*leafPtr)(at(p + 32))).a)
		fmt.Println((*oneLeaf)(at(p+32)).p.b, (**atGeneric[*leaf](p + 32)).a, *(**leaf)(at(p + 40)) == nil)
		*(**leaf)(at(p + 48)) = (*leaf)(at(p))
		fmt.Println(load((*uintptr)(at(p+48))) == p)
		g := &leaf{a: 7}
		heapThird = g
		*(**leaf)(at(p + 56)) = g
		fmt.Println(*(**leaf)(at(p + 56)) == g, uintptr(unsafe.Pointer((**leaf)(at(p+56)))) == p+56)
	})
	try("funcs in memory", func() {
		*(*uintptr)(at(p + 80)) = funcWord(double)
		fmt.Println((*(*func(int) int)(at(p + 80)))(5), (*(*hook)(at(p + 80)))(6), (*atGeneric[func(int) int](p + 80))(7), (*oneFunc)(at(p+80)).f(8))
		*(*func(int) int)(at(p + 88)) = triple
		fmt.Println(load((*uintptr)(at(p+88))) == funcWord(triple), *(*func(int) int)(at(p + 96)) == nil)
		t := (*methods)(at(p + 128))
		*(*func(int) int)(unsafe.Pointer(&t.open)) = double
		fmt.Println(load(&t.open) == funcWord(double), (*(*func(int) int)(unsafe.Pointer(&t.open)))(3))
		memory[20] = 12345 // no func's word
		*(*func(int) int)(at(p + 160)) = triple
		fmt.Println((*(*func(int) int)(at(p + 160)))(2))
	})
	fmt.Println(len(memory))
}
