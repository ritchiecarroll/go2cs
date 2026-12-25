package main

import (
	"fmt"
	"reflect"
)

type arr [3]int
type st struct{ a [2]int }
type g[T any] struct{ v T }

func tn[T any](v T) { fmt.Printf("%T %v\n", v, reflect.TypeOf(v)) }

func main() {
	tn(map[[2]int]string{})
	tn(map[[2]int]string{{1, 2}: "a"})
	tn(map[string][2]int{})
	tn(map[string][2]int{"a": {1, 2}})
	tn([][2]int{})
	tn([][2]int{{1, 2}})
	tn([][][2]int{})
	tn(g[[2]int]{})
	tn(g[[]int]{})
	tn(g[[][2]int]{})
	tn(g[map[[2]int]string]{})
	tn(g[*[2]int]{})
	tn((*[2]int)(nil))
	tn(new([2]int))
	tn((*g[[2]int])(nil))
	tn((chan [2]int)(nil))
	tn(make(chan [2]int))
	tn((func([2]int) [3]string)(nil))
	tn([]arr{})
	tn(map[arr]st{})
	tn(struct{ A [2]int }{})
	tn([]struct{ A [2]int }{})
	tn([2][3]int{})
	tn([][2][3]int{})
	var s [][2]int
	tn(s)
	var m map[[2]int][3]int
	tn(m)
	var a any = s
	_, ok := a.([][3]int)
	_, ok2 := a.([][2]int)
	fmt.Println(ok, ok2)
	a = m
	_, ok = a.(map[[3]int][3]int)
	_, ok2 = a.(map[[2]int][3]int)
	fmt.Println(ok, ok2)
	a = g[[2]int]{}
	_, ok = a.(g[[3]int])
	_, ok2 = a.(g[[2]int])
	fmt.Println(ok, ok2)
	fmt.Println(reflect.TypeOf(s).Elem().Len(), reflect.TypeOf(m).Key().Len(), reflect.TypeOf(m).Elem().Len())
}
