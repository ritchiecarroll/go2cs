package main

import (
	"fmt"
	"reflect"
)

type T struct{}

func (T) M() {}

type Wrapper func(int) int

func conv[F ~func(int) int](f F) Wrapper { return Wrapper(f) }

func main() {
	var t T
	fmt.Println("value method value twice:", reflect.ValueOf(t.M).Pointer() == reflect.ValueOf(t.M).Pointer())
	var u T
	fmt.Println("two receivers:", reflect.ValueOf(t.M).Pointer() == reflect.ValueOf(u.M).Pointer())
	fmt.Println("generic conv:", conv(func(x int) int { return x + 1 })(1))
}
