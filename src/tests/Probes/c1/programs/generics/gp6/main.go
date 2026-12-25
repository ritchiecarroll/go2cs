package main

import "fmt"

func nop() {}

type one[V any] struct{ v V }

func (o *one[V]) par(a [2]V) V { defer nop(); o.v = a[1]; return a[0] }

func par[T any](x T, a [3]T) T { return a[2] }

func (o *one[V]) sum(a [2]V) V { defer nop(); o.v = a[1]; return a[0] }

func sum[T any](x *one[T], a [2]T) T { return a[1] }

func main() {
	o := one[int]{1}
	fmt.Println(o.par([2]int{5, 6}), par(1, [3]int{7, 8, 9}), o.v)
	fmt.Println(o.sum([2]int{5, 6}), o.v)
	fmt.Printf("%T\n", nop)
}
