// The same with a value receiver beside a pointer receiver that holds a defer, and with two plain types.
package main

import "fmt"

type one[V any] struct{ v V }
type three[V any] struct{ v V }
type plainA struct{ v int }
type plainB struct{ v int }

func nop() {}

func (o *one[V]) par(a [2]V) V    { defer nop(); o.v = a[1]; return a[0] }
func (t three[V]) par(a [3]V) V   { return a[2] }
func (p *plainA) set(a [2]int)    { defer nop(); p.v = a[1] }
func (p plainB) set(a [3]int) int { return a[2] }

func free(n int) int { return n + 1 }

func main() {
	o, t := &one[int]{}, three[int]{}
	pa, pb := &plainA{}, plainB{}
	pa.set([2]int{1, 2})
	fmt.Println(o.par([2]int{1, 2}), t.par([3]int{3, 4, 5}), o.v, pa.v, pb.set([3]int{6, 7, 8}))
	fmt.Printf("%T %v\n", free, free(1))
}
