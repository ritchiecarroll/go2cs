package main

import (
	"fmt"
	"reflect"
)

type Lesser[T any] interface{ Less(T) bool }

type Ord2[T Lesser[T]] struct{ V T }

func (o Ord2[T]) Below(t T) bool { return o.V.Less(t) }

type age int

func (a age) Less(b age) bool { return a < b }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

func main() {
	v := Ord2[age]{V: 3}
	fmt.Printf("%T\n", v)
	fmt.Println(reflect.ValueOf(v).MethodByName("Below").Call([]reflect.Value{reflect.ValueOf(age(5))})[0].Bool())
	fmt.Println(reflect.ValueOf(Box[int]{V: 7}).MethodByName("Get").Call(nil)[0].Int())
}
