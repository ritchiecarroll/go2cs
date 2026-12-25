package main

import (
	"fmt"
	"reflect"
)

type Ref struct{ N int }

func (r *Ref) Set(s string) { r.N = len(s) }

type Setter[T any] interface {
	*T
	Set(string)
}

// A named-constraint type whose method calls through PT (a witness carrier).
type Box[T any, PT Setter[T]] struct{ items []T }

func (b *Box[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	b.items = append(b.items, v)
}

func main() {
	b := Box[Ref, *Ref]{}
	b.Put("abc")
	var a any = b
	_, ok := a.(Box[Ref, *Ref])
	fmt.Printf("%T %v %d\n", a, ok, b.items[0].N)
	fmt.Println(reflect.TypeOf(&b).String(), reflect.TypeOf(b).Name())
	fmt.Printf("%v %+v\n", b, b)
}
