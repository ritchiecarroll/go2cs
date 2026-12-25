package main

import (
	"fmt"
	"u9get/ifc"
)

type Lister[T any] interface{ Get() []T }

func main() {
	var a ifc.Getter[[]int] = ifc.Ints{}
	var b ifc.Getter[[]string] = ifc.Strs{}
	var la Lister[int] = a
	var lb Lister[string] = b
	fmt.Println(la.Get(), lb.Get())
}
