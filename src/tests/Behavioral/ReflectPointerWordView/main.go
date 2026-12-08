// ReflectPointerWordView: *(*unsafe.Pointer)(p) where p names a pointer-, map-, channel- or func-typed variable that only
// reflect has the address of.
//
// Go reads and writes such a variable's one machine word. json-iterator's OptionalEncoder and sortKeysMapEncoder do it
// through reflect.New(t).UnsafePointer() and Value.Addr().UnsafePointer(), where no `&x` is in sight.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type T struct{ N int }

func main() {
	elementWords()
	variableWords()
	mapAndChanWords()
	funcWords()
}

// The elements of an array of pointers, through Value.Addr: read, then written with a pointer and with nil.
func elementWords() {
	x, y := &T{1}, &T{2}
	a := [3]*T{x, nil, y}
	v := reflect.ValueOf(&a).Elem()
	w0 := *(*unsafe.Pointer)(v.Index(0).Addr().UnsafePointer())
	w1 := *(*unsafe.Pointer)(v.Index(1).Addr().UnsafePointer())
	fmt.Println("elem read:", (*T)(w0).N, w0 == unsafe.Pointer(x), w1 == nil)

	*(*unsafe.Pointer)(v.Index(1).Addr().UnsafePointer()) = unsafe.Pointer(y)
	*(*unsafe.Pointer)(v.Index(2).Addr().UnsafePointer()) = nil
	fmt.Println("elem written:", a[1].N, a[1] == y, a[2] == nil)
}

// A pointer variable reflect.New made: nil, a store, a read through the typed variable, a write through the loaded word.
func variableWords() {
	b := 7
	p := reflect.New(reflect.TypeOf(&b))
	tok := p.UnsafePointer()
	fmt.Println("var nil:", *(*unsafe.Pointer)(tok) == nil)

	*(*unsafe.Pointer)(tok) = unsafe.Pointer(&b)
	got := p.Elem().Interface().(*int)
	fmt.Println("var written:", *got, got == &b)

	*(*int)(*(*unsafe.Pointer)(tok)) = 8
	fmt.Println("var through:", b)

	*(*unsafe.Pointer)(tok) = nil
	fmt.Println("var cleared:", p.Elem().IsNil())
}

// Map and channel variables: the word's nil test, before and after a value is set.
func mapAndChanWords() {
	m := reflect.New(reflect.TypeOf(map[string]int{}))
	fmt.Println("map nil:", *(*unsafe.Pointer)(m.UnsafePointer()) == nil)
	m.Elem().Set(reflect.ValueOf(map[string]int{"a": 1}))
	fmt.Println("map set:", *(*unsafe.Pointer)(m.UnsafePointer()) != nil)

	c := reflect.New(reflect.TypeOf(make(chan int)))
	fmt.Println("chan nil:", *(*unsafe.Pointer)(c.UnsafePointer()) == nil)
	c.Elem().Set(reflect.ValueOf(make(chan int, 1)))
	fmt.Println("chan set:", *(*unsafe.Pointer)(c.UnsafePointer()) != nil)
}

// A func variable: the word's nil test, before and after a value is set.
func funcWords() {
	f := reflect.New(reflect.TypeOf(func() int { return 0 }))
	fmt.Println("func nil:", *(*unsafe.Pointer)(f.UnsafePointer()) == nil)
	f.Elem().Set(reflect.ValueOf(func() int { return 3 }))
	fmt.Println("func set:", *(*unsafe.Pointer)(f.UnsafePointer()) != nil)
}
