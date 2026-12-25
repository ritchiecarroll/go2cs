package main

import (
	"fmt"
	"reflect"
)

type T struct{}

func (T) M(c <-chan int) {}

func main() {
	fmt.Printf("%T %v\n", T{}.M, reflect.TypeOf(T{}.M).In(0))
}
