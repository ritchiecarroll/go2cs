// ChanDirectionLiveConversion guards the explicit conversion of a LIVE bidirectional channel
// to a directional type: (<-chan int)(c) and (chan<- int)(c). Go makes a value of a new type
// there. The converter stamped the narrowing at assignment, argument, result and typed var,
// and stamped a conversion of nil, but emitted a live conversion as a plain cast, so the
// value kept no direction: %T, ChanDir, AssignableTo, reflect Set and Convert all answered
// as for the bidirectional channel. These rows are the sources i9 measured in the reflect
// assignability matrix that stayed wrong after the golib named-chan cure.
package main

import (
	"fmt"
	"reflect"
)

func describe(v any) string {
	t := reflect.TypeOf(v)
	return fmt.Sprintf("%T %v", v, t.ChanDir())
}

func main() {
	c := make(chan int, 4)
	r := (<-chan int)(c)
	s := (chan<- int)(c)

	fmt.Printf("%T %T %T\n", c, r, s)
	fmt.Println(reflect.TypeOf(r).ChanDir(), reflect.TypeOf(s).ChanDir(), reflect.TypeOf(c).ChanDir())

	// The conversion as an argument to an interface parameter, with no named result in between.
	fmt.Println(describe((<-chan int)(c)), "|", describe((chan<- int)(c)), "|", describe(c))

	bidiT := reflect.TypeOf(c)
	fmt.Println("assignable r->bidi:", reflect.TypeOf(r).AssignableTo(bidiT), "bidi->r:", bidiT.AssignableTo(reflect.TypeOf(r)))
	fmt.Println("assignable s->r:", reflect.TypeOf(s).AssignableTo(reflect.TypeOf(r)))

	var dst chan int
	func() {
		defer func() { fmt.Println("set recv into bidi panics:", recover() != nil) }()
		reflect.ValueOf(&dst).Elem().Set(reflect.ValueOf(r))
	}()

	cv := reflect.ValueOf(c).Convert(reflect.TypeOf(r))
	fmt.Println("convert:", cv.Type(), cv.Type().ChanDir())

	// The narrowed values still share the channel: a send on s is a receive on r.
	s <- 7
	fmt.Println("recv:", <-r, "same channel:", reflect.ValueOf(r).Pointer() == reflect.ValueOf(c).Pointer())
}
