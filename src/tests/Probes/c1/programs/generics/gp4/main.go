package main

import (
	"fmt"
	"reflect"
)

func nop() {}

func free(n [4]int) int { return n[0] }

type one[V any] struct{ v V }
type two[V any] struct{ v V }

func (o *one[V]) par(c <-chan V) <-chan V { defer nop(); return c }
func (t *two[V]) par(c chan V) chan V     { defer nop(); return c }

func gen() <-chan int { return nil }

func main() {
	fmt.Printf("%T %T\n", free, gen)
	o, t := one[int]{1}, two[int]{2}
	fmt.Println(o.par(nil) == nil, t.par(nil) == nil)
	fmt.Printf("%T %T\n%T %T\n", o.par, t.par, (*one[int]).par, (*two[int]).par)
	fmt.Println(reflect.TypeOf((*one[int]).par).In(1).ChanDir(), reflect.TypeOf((*two[int]).par).In(1).ChanDir())
}
