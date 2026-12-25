// The full-trim generics probe (docs/PLAN-golib-full-trim.md, stage 2, COORD condition 3): golib must read a GENERIC
// Go struct's fields under a full trim. fmt formats each struct through reflection, and reflect names its fields.
package main

import (
	"fmt"
	"reflect"
)

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

type Box[T any] struct {
	inner T
	n     int
}

type Plain struct {
	a int
	s string
}

func main() {
	p := Pair[string, int]{"a", 1}
	fmt.Printf("%v %+v\n", p, p)

	b := Box[Plain]{Plain{2, "x"}, 3}
	fmt.Printf("%+v\n", b)

	t := reflect.TypeOf(p)
	fmt.Println(t.NumField(), t.Field(0).Name, t.Field(1).Type)

	fmt.Println(reflect.DeepEqual(b, Box[Plain]{Plain{2, "x"}, 3}))
	fmt.Printf("%v\n", Plain{7, "plain"})
}
