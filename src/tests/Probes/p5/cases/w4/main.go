package main

import (
	"fmt"
	"reflect"
)

type abcdefg1 struct{ A int }
type abcdefg2 struct{ A int }
type S interface{}

func main() {
	a, b := reflect.TypeOf(abcdefg1{}), reflect.TypeOf(abcdefg2{})
	fmt.Println(a == b, fmt.Sprintf("%p", a) == fmt.Sprintf("%p", b))
	m := map[reflect.Type]int{a: 1, b: 2}
	fmt.Println(len(m), m[a], m[b])
	n := map[any]int{a: 1, b: 2}
	fmt.Println(len(n))
	k := map[S]int{abcdefg1{1}: 1, abcdefg2{1}: 2, abcdefg1{2}: 3, abcdefg2{0}: 4}
	fmt.Println(len(k), len(fmt.Sprint(k)))
	pa, pb := reflect.ValueOf(a).UnsafePointer(), reflect.ValueOf(b).UnsafePointer()
	fmt.Println(pa == pb, reflect.DeepEqual(a, b))
	v := reflect.NewAt(reflect.TypeOf(a).Elem(), pa)
	fmt.Println(v.Type())
}
