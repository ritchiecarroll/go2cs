// Go semantics for the four NewAt probe arms (G's review of I9-NEWAT-CROSS).
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type Info struct{ id int64 }

type State struct {
	mi  *Info
	tag int64
}

type stateView State

type Msg struct {
	st   State
	size int64
}

type Named struct {
	Name string
	N    int
}

type NameOnly struct{ Name string }

func main() {
	m := &Msg{st: State{tag: 41}, size: 3}
	v := reflect.NewAt(reflect.TypeOf(stateView{}), unsafe.Pointer(m)).Elem()
	fmt.Println("P1 first field by definition:", v.Field(1).Int(), v.Type())

	w := int64(0x100000002)
	pw := (*int32)(unsafe.Pointer(&w))
	fmt.Printf("P2 narrow view read back as int64: %x\n", reflect.NewAt(reflect.TypeOf(int64(0)), unsafe.Pointer(pw)).Elem().Int())

	m2 := &Msg{st: State{tag: 7}, size: 3}
	c := reflect.NewAt(reflect.TypeOf(Msg{}), unsafe.Pointer(&m2.st))
	fmt.Println("P3 first-field view to its container:", c.Interface() == any(m2), c.Elem().Field(1).Int())

	s := Named{Name: "go", N: 5}
	fmt.Println("P4 string-holding prefix:", reflect.NewAt(reflect.TypeOf(NameOnly{}), unsafe.Pointer(&s)).Elem().Field(0).String())
}
