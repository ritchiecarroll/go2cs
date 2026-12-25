package main

import (
	"fmt"
	"reflect"
)

func nop() {}

func free(n [4]int) int { return n[0] }

type one[V any] struct{ v V }
type two[V any] struct{ v V }

func (o *one[V]) par(a [2]V) V { defer nop(); o.v = a[1]; return a[0] }
func (t *two[V]) par(a [3]V) V { defer nop(); t.v = a[2]; return a[0] }
func main() {
	fmt.Printf("%T\n", free)
	o, t := one[int]{1}, two[int]{2}
	fmt.Println(o.par([2]int{3, 4}), t.par([3]int{5, 6, 7}), o.v, t.v)
	fmt.Println(reflect.TypeOf(free).In(0).Len(), reflect.TypeOf(&o).NumMethod())
	f, g := o.par, (*two[int]).par
	fmt.Println(f([2]int{8}), g(&t, [3]int{9}))
}
