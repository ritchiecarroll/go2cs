// A decoder's step: a new value of a struct field's own type, filled and stored. The field's type is a defined empty
// interface, and beside it a plain one.
package main

import (
	"fmt"
	"reflect"
)

type Any interface{}

type T struct {
	A Any
	P interface{}
	N int
}

func fill(v any, i int, x any) {
	f := reflect.ValueOf(v).Elem().Field(i)
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("field", i, "PANIC", r)
		}
	}()
	n := reflect.New(reflect.TypeOf(v).Elem().Field(i).Type).Elem()
	n.Set(reflect.ValueOf(x))
	f.Set(n)
	fmt.Println("field", i, "is", f.Interface())
}

func main() {
	var t T
	fill(&t, 0, 5)
	fill(&t, 1, 6)
	fill(&t, 2, 7)
	fmt.Println(t.A, t.P, t.N)
}
