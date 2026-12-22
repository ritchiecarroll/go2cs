// ChanDirectionLiterals guards the narrowing of a LIVE bidirectional channel into a directional
// slot of a composite literal, and into a channel whose element type is directional. Go makes a
// value of the directional type there, exactly as at assignment. The converter re-stamped the
// direction at assignment, argument, result, typed var and explicit conversion, but not at a struct
// literal field (keyed or positional), a map or slice or array literal element, or a send operand,
// so reflect read the bidirectional type for each of them. A value of a DEFINED channel type
// converted or assigned to a directional type is the same narrowing, and so is a conversion
// written as a select arm's channel operand. The zero value of an address-taken directional
// local carries its direction too.
package main

import (
	"fmt"
	"reflect"
)

type h struct{ R <-chan int }

type hs struct{ S chan<- int }

type C chan int

func recvDir(r <-chan int) string { return reflect.TypeOf(r).String() }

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

	// A nil directional local whose address is taken holds a directional nil, so a reflect Set
	// of a value of its own direction through the pointer is accepted.
	var rdst <-chan int
	reflect.ValueOf(&rdst).Elem().Set(reflect.ValueOf(v.R))
	fmt.Println("set into directional local:", rdst == v.R, reflect.TypeOf(rdst))

	// A DEFINED channel type narrows the same way, by conversion and by assignment.
	dc := C(ch)
	var dr <-chan int = dc
	fmt.Println(reflect.TypeOf((<-chan int)(dc)), reflect.TypeOf((chan<- int)(dc)), reflect.TypeOf(dr))
	fmt.Println(recvDir(dc), reflect.TypeOf(any(h{R: dc}.R)), reflect.TypeOf([]<-chan int{dc}[0]))

	// A conversion as a select arm's channel operand.
	select {
	case (chan<- int)(ch) <- 6:
	}
	select {
	case x := <-(<-chan int)(ch):
		fmt.Println("select received", x)
	}

	// The narrowed copies still share the channel: identity and buffer are the same.
	fmt.Println(cap(v.R), cap(got), v.R == got, m["a"] == got)

	followups()
}
