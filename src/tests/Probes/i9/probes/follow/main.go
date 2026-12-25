package main

import (
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type eface struct{ typ, data unsafe.Pointer }
type F2 func() int
type UP unsafe.Pointer
type namedMap map[string]int
type node struct{ n int }
type P1 struct{ p *int }
type P2 struct {
	_ struct{}
	m map[string]int
}

func words(v any) eface                    { return *(*eface)(unsafe.Pointer(&v)) }
func load(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }
func store(p, w unsafe.Pointer)            { *(*unsafe.Pointer)(p) = w }
func static() int                          { return 11 }

func pack(typ, data unsafe.Pointer) (back any) {
	var h eface // fields, not eface{typ, data}: that literal is a converter defect of its own
	h.typ = typ
	h.data = data
	*(*eface)(unsafe.Pointer(&back)) = h
	return back
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	x := &node{42}
	f := func() int { return x.n }
	s := static
	m := map[string]int{"a": 1}
	nm := namedMap{"a": 2}
	c := make(chan int, 1)
	c <- 3
	var arr any = [1]*node{x}

	// A word loaded from the variable, handed back through a header.
	try("A func", func() any { return pack(words(f).typ, load(unsafe.Pointer(&f))).(func() int)() })
	try("A static func", func() any { return pack(words(s).typ, load(unsafe.Pointer(&s))).(func() int)() })
	try("A func, direct load", func() any { return pack(words(f).typ, *(*unsafe.Pointer)(unsafe.Pointer(&f))).(func() int)() })
	try("A func as F2", func() any { return pack(words(F2(nil)).typ, load(unsafe.Pointer(&f))).(F2)() })
	try("A map", func() any { b := pack(words(m).typ, load(unsafe.Pointer(&m))).(map[string]int); b["z"] = 9; return fmt.Sprint(b["a"], m["z"]) })
	try("A named map", func() any { return pack(words(nm).typ, load(unsafe.Pointer(&nm))).(namedMap)["a"] })
	try("A map as namedMap", func() any { return pack(words(nm).typ, load(unsafe.Pointer(&m))).(namedMap)["a"] })
	try("A chan", func() any { return <-pack(words(c).typ, load(unsafe.Pointer(&c))).(chan int) })
	try("A pointer", func() any { return pack(words(x).typ, load(unsafe.Pointer(&x))).(*node).n })
	try("A data words round trip", func() any { return fmt.Sprint(pack(words(f).typ, words(f).data).(func() int)(), words(arr).data != nil) })
	try("A header func as F2", func() any { return pack(words(F2(nil)).typ, words(f).data).(F2)() })

	// A func word stored into a variable of another func type is still that func's word.
	var f2 F2
	try("B store through a parameter", func() any { store(unsafe.Pointer(&f2), load(unsafe.Pointer(&f))); return f2() })
	*(*unsafe.Pointer)(unsafe.Pointer(&f2)) = load(unsafe.Pointer(&f))
	try("B call", func() any { return f2() })
	try("B one word", func() any { return load(unsafe.Pointer(&f2)) == words(f).data })
	try("B data word", func() any { return words(f2).data == words(f).data })
	try("B direct load", func() any { return *(*unsafe.Pointer)(unsafe.Pointer(&f2)) == load(unsafe.Pointer(&f)) })
	f3 := F2(f)
	try("B converted", func() any { return load(unsafe.Pointer(&f3)) == words(f).data })
	var s2 F2
	*(*unsafe.Pointer)(unsafe.Pointer(&s2)) = load(unsafe.Pointer(&s))
	try("B static", func() any { return fmt.Sprint(s2(), load(unsafe.Pointer(&s2)) == words(s).data) })
	// The first variable goes; the word of the second still names the func.
	word := uintptr(load(unsafe.Pointer(&f2)))
	f, f3 = nil, nil
	for i := 0; i < 5; i++ {
		runtime.GC()
	}
	try("B after a collection", func() any {
		var f4 func() int
		store(unsafe.Pointer(&f4), load(unsafe.Pointer(&f2)))
		return fmt.Sprint(f4(), uintptr(load(unsafe.Pointer(&f4))) == word)
	})

	// A defined type over unsafe.Pointer is one pointer word too.
	up := unsafe.Pointer(x)
	try("UP word", func() any { return words(UP(up)).data == up })
	try("UP nil", func() any { return words(UP(nil)).data == nil })
	try("UP two reads", func() any { return words(UP(up)).data == words(UP(up)).data })
	try("UP two words", func() any { v := any(UP(up)); return (*[2]unsafe.Pointer)(unsafe.Pointer(&v))[1] == up })
	try("UP round trip", func() any { return unsafe.Pointer(pack(words(UP(up)).typ, words(UP(up)).data).(UP)) == up })
	try("UP nil round trip", func() any { return unsafe.Pointer(pack(words(UP(nil)).typ, nil).(UP)) == nil })
	try("UP from a pointer", func() any { return (*node)(pack(words(UP(nil)).typ, up).(UP)).n })
	try("UP type", func() any { return reflect.TypeOf(pack(words(UP(nil)).typ, nil)).String() })
	try("UP loaded", func() any { u := UP(up); return load(unsafe.Pointer(&u)) == up })

	// A nil Data word is the zero value of any type that is one pointer word, whoever the nil word came from.
	one := 1
	nilWord := func(v any) any { return pack(words(v).typ, nil) }
	try("N map", func() any { return nilWord(m).(map[string]int) == nil })
	try("N named map", func() any { return nilWord(nm).(namedMap) == nil })
	try("N chan", func() any { return nilWord(c).(chan int) == nil })
	try("N directed chan", func() any { v := nilWord((<-chan int)(c)); return fmt.Sprintf("%T %v", v, v.(<-chan int) == nil) })
	try("N func", func() any { return nilWord(s).(func() int) == nil })
	try("N [1]*int", func() any { v := nilWord([1]*int{&one}); return fmt.Sprintf("%T %v %v", v, len(v.([1]*int)), v.([1]*int)[0] == nil) })
	try("N [1]map", func() any { v := nilWord([1]map[string]int{m}); return fmt.Sprintf("%T %v", v, v.([1]map[string]int)[0] == nil) })
	try("N [1][1]*int", func() any { v := nilWord([1][1]*int{{&one}}); return fmt.Sprintf("%T %v", v, v.([1][1]*int)[0][0] == nil) })
	try("N P1", func() any { return nilWord(P1{&one}).(P1).p == nil })
	try("N P2", func() any { return nilWord(P2{m: m}).(P2).m == nil })
	try("N pointer", func() any { return nilWord(x).(*node) == nil })
	try("N own word", func() any { return pack(words(P1{}).typ, words(P1{}).data).(P1).p == nil })
	try("N P1's word as [1]*int", func() any { return pack(words([1]*int{}).typ, words(P1{}).data).([1]*int)[0] == nil })
	try("N map's word as P1", func() any { return pack(words(P1{}).typ, words(map[string]int(nil)).data).(P1).p == nil })
	try("N [1]*int's word as map", func() any { return pack(words(m).typ, words([1]*int{}).data).(map[string]int) == nil })
	try("N P1's word as *P1", func() any { return pack(words(&P1{}).typ, words(P1{}).data).(*P1) == nil })
	try("N map's word as *map", func() any { return pack(words(&m).typ, words(map[string]int(nil)).data).(*map[string]int) == nil })
	try("N P1's word as *int", func() any { return pack(words(&one).typ, words(P1{}).data).(*int) == nil })
	try("N P1's word as func", func() any { return pack(words(s).typ, words(P1{}).data).(func() int) == nil })

	// Storing into a variable of a one-word type: nil, another variable's word, an interface's Data word.
	cleared := func(p unsafe.Pointer) { store(p, nil) }
	try("S nil map", func() any { v := map[string]int{"a": 1}; cleared(unsafe.Pointer(&v)); return v == nil })
	try("S nil named map", func() any { v := namedMap{"a": 1}; cleared(unsafe.Pointer(&v)); return v == nil })
	try("S nil chan", func() any { v := make(chan int); cleared(unsafe.Pointer(&v)); return v == nil })
	try("S nil func", func() any { v := s; cleared(unsafe.Pointer(&v)); return v == nil })
	try("S nil pointer", func() any { v := x; cleared(unsafe.Pointer(&v)); return v == nil })
	try("S nil map, direct", func() any { v := map[string]int{"a": 1}; *(*unsafe.Pointer)(unsafe.Pointer(&v)) = nil; return v == nil })
	try("S nil word of a map", func() any { v := map[string]int{"a": 1}; store(unsafe.Pointer(&v), words(map[string]int(nil)).data); return v == nil })
	try("S map", func() any { var v map[string]int; store(unsafe.Pointer(&v), load(unsafe.Pointer(&m))); v["s"] = 7; return m["s"] })
	try("S map into namedMap", func() any { var v namedMap; store(unsafe.Pointer(&v), load(unsafe.Pointer(&m))); return v["a"] })
	try("S namedMap into map", func() any { var v map[string]int; store(unsafe.Pointer(&v), load(unsafe.Pointer(&nm))); return v["a"] })
	try("S map's Data word", func() any { var v map[string]int; store(unsafe.Pointer(&v), words(m).data); v["d"] = 8; return m["d"] })
	try("S chan's Data word", func() any { var v chan int; store(unsafe.Pointer(&v), words(c).data); return v == c })
	try("S func's Data word", func() any { var v func() int; store(unsafe.Pointer(&v), words(s).data); return v() })
	try("S func into F2", func() any { var v F2; store(unsafe.Pointer(&v), words(s).data); return v() })
	try("D nil map word read as the map", func() any { w := words(map[string]int(nil)).data; return *(*map[string]int)(unsafe.Pointer(&w)) == nil })
	try("D nil P1 word read as P1", func() any { w := words(P1{}).data; return (*(*P1)(unsafe.Pointer(&w))).p == nil })
	try("D nil func word read as the func", func() any { w := words((func() int)(nil)).data; return *(*func() int)(unsafe.Pointer(&w)) == nil })
	try("T directed chan, live", func() any { return fmt.Sprintf("%T", any((<-chan int)(c))) })
}
