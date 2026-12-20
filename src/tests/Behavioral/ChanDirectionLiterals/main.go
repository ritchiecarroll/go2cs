// ChanDirectionLiterals guards the narrowing of a LIVE bidirectional channel into a directional
// slot of a composite literal, and into a channel whose element type is directional. Go makes a
// value of the directional type there, exactly as at assignment. The converter re-stamped the
// direction at assignment, argument, result, typed var and explicit conversion, but not at a struct
// literal field (keyed or positional), a map or slice or array literal element, or a send operand,
// so reflect read the bidirectional type for each of them.
package main

import (
	"fmt"
	"reflect"
)

type h struct{ R <-chan int }

type hs struct{ S chan<- int }

func main() {
	ch := make(chan int, 1)

	v := h{R: ch}
	w := hs{ch}
	p := &h{R: ch}
	m := map[string]<-chan int{"a": ch}
	s := []chan<- int{ch}
	a := [1]<-chan int{ch}
	cc := make(chan (<-chan int), 1)
	cc <- ch
	got := <-cc

	fmt.Println(reflect.ValueOf(v).Field(0).Type())
	fmt.Println(reflect.ValueOf(w).Field(0).Type())
	fmt.Println(reflect.ValueOf(*p).Field(0).Type())
	fmt.Println(reflect.ValueOf(m["a"]).Type())
	fmt.Println(reflect.ValueOf(s[0]).Type())
	fmt.Println(reflect.ValueOf(a[0]).Type())
	fmt.Println(reflect.ValueOf(got).Type())

	// The field's value is a <-chan int, so Go refuses to Set it into a bidirectional slot.
	var dst chan int
	func() {
		defer func() { fmt.Println("set field into bidi panics:", recover() != nil) }()
		reflect.ValueOf(&dst).Elem().Set(reflect.ValueOf(v).Field(0))
	}()

	// The narrowed copies still share the channel: identity and buffer are the same.
	fmt.Println(cap(v.R), cap(got), v.R == got, m["a"] == got)
}
