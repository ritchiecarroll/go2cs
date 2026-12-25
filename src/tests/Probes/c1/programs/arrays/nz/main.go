package main

import (
	"fmt"
	"reflect"
)

type C chan<- int

func main() {
	fmt.Println(reflect.TypeOf((*[4]int)(nil)).Elem(), reflect.TypeFor[[4]int](), reflect.TypeOf((**[4]int)(nil)).Elem(), reflect.TypeOf((*C)(nil)).Elem())
	var p *[4]int
	var q *chan<- int
	fmt.Println(reflect.TypeOf(p), reflect.TypeOf(q))
	x := (*chan<- int)(nil)
	fmt.Println(x == nil, reflect.TypeOf(x))
}
