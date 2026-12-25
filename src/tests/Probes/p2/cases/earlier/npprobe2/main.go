package main

import (
	"fmt"
	"reflect"
)

type S struct{ p *[2]int8 }

var g *[5]uint16
var gz *[6]int = nil

func pass(x *[9]int) any { return x }

func main() {
	var q *[3]int = nil
	fmt.Println("1", reflect.TypeOf(&q).Elem().Elem())
	fmt.Println("2", reflect.TypeOf(&g).Elem().Elem())
	var s S
	fmt.Println("3", reflect.TypeOf(&s.p).Elem().Elem())
	sl := []*[4]int{nil}
	fmt.Println("4", reflect.TypeOf(sl[0]).Elem(), reflect.TypeOf(sl).Elem().Elem())
	mp := map[string]*[4]int{}
	fmt.Println("5", reflect.TypeOf(mp["x"]).Elem(), reflect.TypeOf(mp).Elem().Elem())
	fmt.Println("6", reflect.TypeOf(pass(nil)).Elem())
	var q2 *[3]int
	q2 = nil
	fmt.Println("7", reflect.TypeOf(q2).Elem())
	m1 := map[string][4]int{}
	m2 := make(map[string][4]int)
	var m3 map[string][4]int
	m4 := map[string][4]int{"a": {}}
	fmt.Println("8", reflect.TypeOf(m1).Elem(), reflect.TypeOf(m2).Elem(), reflect.TypeOf(m3).Elem(), reflect.TypeOf(m4).Elem())
	s1 := [][4]int{}
	s2 := make([][4]int, 0)
	fmt.Println("9", reflect.TypeOf(s1).Elem(), reflect.TypeOf(s2).Elem())
	fmt.Printf("10 %v %v\n", m1, m4)
	var a any = m1
	fmt.Printf("11 %T\n", a)
	ch := make(chan *[4]int, 1)
	ch <- nil
	fmt.Println("12", reflect.TypeOf(<-ch).Elem())
	var arr [2]*[4]int
	fmt.Println("13", reflect.TypeOf(arr[1]).Elem())
	fmt.Println("14", reflect.ValueOf(&s).Elem().Field(0).Type().Elem())
}
