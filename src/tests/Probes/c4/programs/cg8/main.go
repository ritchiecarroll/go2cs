package main

import (
	"context"
	"fmt"
	"reflect"
)

func toAny[T any](v T) any { return v }

func isZero[T any](v T) bool { var z T; return reflect.DeepEqual(v, z) }

func same[T any](a, b T) bool { return reflect.DeepEqual(a, b) }

func none() <-chan int { return nil }

type S struct{ C <-chan int }
type G[T any] struct{ V T }

func ask[T any](name string, v, want T) {
	d := any(want)
	_ = d
	fmt.Println(name, reflect.DeepEqual(toAny(v), toAny(want)))
}

func main() {
	var done <-chan int
	var in S
	var arr [1]<-chan int
	list := make([]<-chan int, 1)
	m := map[string]<-chan int{}
	fmt.Println("variable", reflect.DeepEqual(toAny(done), done), reflect.TypeOf(toAny(done)) == reflect.TypeOf(done))
	fmt.Println("literal", reflect.DeepEqual(toAny((<-chan int)(nil)), done), reflect.TypeOf(toAny((<-chan int)(nil))) == reflect.TypeOf(done))
	fmt.Println("field", reflect.DeepEqual(toAny(in.C), done), reflect.TypeOf(toAny(in.C)) == reflect.TypeOf(done))
	fmt.Println("result", reflect.DeepEqual(toAny(none()), done), reflect.TypeOf(toAny(none())) == reflect.TypeOf(done))
	fmt.Println("array", reflect.DeepEqual(toAny(arr[0]), done), reflect.TypeOf(toAny(arr[0])) == reflect.TypeOf(done))
	fmt.Println("slice", reflect.DeepEqual(toAny(list[0]), done), reflect.TypeOf(toAny(list[0])) == reflect.TypeOf(done))
	fmt.Println("map", reflect.DeepEqual(toAny(m["a"]), done), reflect.TypeOf(toAny(m["a"])) == reflect.TypeOf(done))
	fmt.Println("generic field", reflect.DeepEqual(toAny(G[<-chan int]{}.V), done), reflect.TypeOf(toAny(G[<-chan int]{}.V)) == reflect.TypeOf(done))
	c := context.Background().Done()
	fmt.Println("context", reflect.DeepEqual(toAny(c), (<-chan struct{})(nil)), isZero(c), isZero(context.Background().Done()))
	fmt.Println("isZero", isZero(done), isZero(none()), isZero(in.C), isZero(arr[0]))
	fmt.Println("same", same(done, nil), same(none(), nil), same(none(), done), same(done, done))
	v := none()
	fmt.Println("kept in a variable", reflect.DeepEqual(toAny(v), done), reflect.DeepEqual(toAny((<-chan int)(none())), done))
	fmt.Println("no generic", reflect.DeepEqual(none(), done), reflect.DeepEqual(arr[0], done), reflect.DeepEqual(m["a"], done))
	fmt.Println("==", toAny(none()) == any(done), toAny(arr[0]) == any(done))
	fmt.Println("IsNil", reflect.ValueOf(toAny(none())).IsNil(), reflect.ValueOf(toAny(done)).IsZero())
	ask("ask", none(), done)
}
