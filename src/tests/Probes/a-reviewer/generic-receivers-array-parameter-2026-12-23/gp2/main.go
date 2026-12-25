// The same, and only one of the two methods holds a defer. The type of a function of the package is then printed.
package main

import "fmt"

type one[V any] struct{ v V }
type two[V any] struct{ v V }

func nop() {}

func (o *one[V]) par(a [2]V) V { defer nop(); o.v = a[1]; return a[0] }
func (t *two[V]) par(a [3]V) V { t.v = a[2]; return a[0] }

func free(n int) int { return n + 1 }

func main() {
	o, t := &one[int]{}, &two[int]{}
	fmt.Println(o.par([2]int{1, 2}), t.par([3]int{3, 4, 5}), o.v, t.v)
	fmt.Printf("%T %v\n", free, free(1))
}
