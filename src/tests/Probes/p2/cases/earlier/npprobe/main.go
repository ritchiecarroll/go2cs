package main

import (
	"fmt"
	"reflect"
)

type S struct{ p *[2]int8 }

var g *[5]uint16
var gz *[6]int = nil

func ret() *[7]int { return nil }

func main() {
	var p *[4]int32
	fmt.Println(reflect.TypeOf(p).Elem())
	var q *[3]int = nil
	fmt.Println(reflect.TypeOf(q).Elem())
	fmt.Println(reflect.TypeOf(g).Elem(), reflect.TypeOf(gz).Elem())
	var s S
	fmt.Println(reflect.TypeOf(s.p).Elem())
	fmt.Println(reflect.TypeOf(ret()).Elem())
	r := (*[8]byte)(nil)
	fmt.Println(reflect.TypeOf(r).Elem())
	var i any = p
	fmt.Println(reflect.TypeOf(i).Elem())
	m := map[string][4]int{}
	fmt.Println(reflect.TypeOf(m).Elem())
	var a [4]int
	fmt.Printf("%T %v\n", a, reflect.TypeOf(a))
}
