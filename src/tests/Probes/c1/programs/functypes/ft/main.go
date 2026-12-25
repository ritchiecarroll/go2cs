package main

import (
	"fmt"
	"reflect"
)

type T struct{ n int }

func (T) M(c <-chan int, a [2]int, f func([3]int) <-chan int) ([4]byte, chan<- int) {
	return [4]byte{}, nil
}
func (*T) P(c <-chan int, a [2]int) [4]byte { return [4]byte{} }

type S struct {
	F func(<-chan int, [2]int) [4]byte
	G []func() [4]byte
}

func take(f func(<-chan int, [2]int) [4]byte) {}

func main() {
	t := T{}
	p := &t
	var n func(<-chan int, [2]int) [4]byte
	l := func(c <-chan int, a [2]int) [4]byte { return [4]byte{} }
	fmt.Println(reflect.TypeOf(l), reflect.TypeOf(n), reflect.TypeOf(t.M), reflect.TypeOf(p.P), reflect.TypeOf(t.P))
	fmt.Println(reflect.TypeOf((func(<-chan int, [2]int) [4]byte)(nil)), reflect.TypeOf((*func(<-chan int, [2]int) [4]byte)(nil)).Elem(), reflect.TypeFor[func(<-chan int, [2]int) [4]byte]())
	fmt.Println(reflect.TypeOf(S{}).Field(0).Type, reflect.TypeOf(S{}).Field(1).Type, reflect.ValueOf(S{F: l}).Field(0).Type())
	fmt.Println(reflect.ValueOf(t).Method(0).Type(), reflect.ValueOf(p).MethodByName("P").Type())
	var a any = n
	fmt.Printf("%T %T\n", a, S{}.F)
	s := []any{n, l, t.M}
	fmt.Printf("%T\n", s[0])
	f := t.M
	fmt.Println(reflect.TypeOf(f))
	take(p.P)
}
