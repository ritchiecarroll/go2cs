package main

import (
	"fmt"
	"reflect"
)

type table [3][2]int
type ints [3]int
type holder struct{ T table }

func main() {
	var a table
	fmt.Println(reflect.Copy(reflect.ValueOf(&a).Elem(), reflect.ValueOf([][2]int{{1, 2}})), a)
	b := table{}
	fmt.Println(reflect.Copy(reflect.ValueOf(&b).Elem(), reflect.ValueOf([][2]int{{1, 2}})), b)
	var c ints
	fmt.Println(reflect.Copy(reflect.ValueOf(&c).Elem(), reflect.ValueOf([]int{1, 2})), c)
	var d [3][2]int
	fmt.Println(reflect.Copy(reflect.ValueOf(&d).Elem(), reflect.ValueOf([][2]int{{1, 2}})), d)
	var h holder
	fmt.Println(reflect.Copy(reflect.ValueOf(&h).Elem().Field(0), reflect.ValueOf([][2]int{{1, 2}})), h)
	p := new(table)
	fmt.Println(reflect.Copy(reflect.ValueOf(p).Elem(), reflect.ValueOf([][2]int{{1, 2}})), *p)
	n := reflect.New(reflect.TypeOf(table{}))
	fmt.Println(reflect.Copy(n.Elem(), reflect.ValueOf([][2]int{{1, 2}})), n.Elem())
	var e table
	reflect.ValueOf(&e).Elem().Index(1).Index(0).SetInt(4)
	reflect.ValueOf(&e).Elem().Index(2).Set(reflect.ValueOf([2]int{5, 6}))
	fmt.Println(e)
	s := make([]table, 2)
	fmt.Println(reflect.Copy(reflect.ValueOf(s).Index(1), reflect.ValueOf([][2]int{{1, 2}})), s)
	k := e[:]
	reflect.Copy(reflect.ValueOf(&e).Elem(), reflect.ValueOf([][2]int{{7, 7}}))
	fmt.Println(k, e)
}
