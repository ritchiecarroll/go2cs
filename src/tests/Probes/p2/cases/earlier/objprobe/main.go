package main

import (
	"fmt"
	"io"
	"reflect"
)

type G[T any] interface{ Get() T }

type L G[any]

type R io.Reader

type A = G[any]

func main() {
	fmt.Println(reflect.TypeOf((*L)(nil)).Elem().Kind())
	fmt.Println(reflect.TypeOf((*G[any])(nil)).Elem().Kind())
	fmt.Println(reflect.TypeOf((*R)(nil)).Elem().Kind())
	var p *L
	var q *G[any] = (*G[any])(p)
	fmt.Println(p == nil, q == nil)
	var a any = (*A)(nil)
	fmt.Println(a != nil)
}
