package main

import (
	"fmt"
	"reflect"
)

func toAny[T any](v T) any { return v }

func isZero[T any](v T) bool { var z T; return reflect.DeepEqual(v, z) }

func same[T any](a, b T) bool { return reflect.DeepEqual(a, b) }

func typeOf[T any](v T) reflect.Type { return reflect.TypeOf(v) }

func typeFor[T any](v T) reflect.Type { return reflect.TypeFor[T]() }

func main() {
	var done <-chan int
	fmt.Println("DeepEqual", reflect.DeepEqual(toAny(done), done))
	fmt.Println("TypeOf", reflect.TypeOf(toAny(done)) == reflect.TypeOf(done))

	made := (<-chan int)(make(chan int))
	fmt.Println("both generic", isZero(done), same(done, nil), reflect.DeepEqual(toAny(done), toAny(done)), typeOf(done) == typeOf(done))
	fmt.Println("no generic", reflect.DeepEqual(done, (<-chan int)(nil)), reflect.DeepEqual(any(done), done))
	fmt.Println("made", reflect.DeepEqual(toAny(made), made), typeOf(made) == reflect.TypeOf(made))
	fmt.Println("instead", toAny(done) == any(done), typeFor(done) == reflect.TypeOf(done))
	fmt.Println("nil beside made", typeOf(done) == typeOf(made))
	fmt.Println("in a struct", reflect.DeepEqual(toAny(struct{ C <-chan int }{}), struct{ C <-chan int }{}))
	fmt.Println("both ways", reflect.DeepEqual(toAny((chan int)(nil)), (chan int)(nil)), reflect.DeepEqual(toAny(done), (chan int)(nil)))
}
