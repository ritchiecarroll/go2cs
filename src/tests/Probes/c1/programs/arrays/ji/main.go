package main

import (
	"fmt"
	"reflect"
)

type A [3]int
type B A

func main() {
	b := B{1, 2, 3}
	fmt.Println(reflect.ValueOf(&b).Elem().Slice(0, 2))
}
