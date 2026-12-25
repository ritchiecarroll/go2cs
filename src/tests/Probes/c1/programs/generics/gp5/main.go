package main

import "fmt"

func nop() {}

type one[V any] struct{ v V }
type two[V any] struct{ v V }

func (o *one[V]) par(c <-chan V) V { defer func() { nop(); o.v = <-c }(); return o.v }
func (t *two[V]) par(c chan V) V   { defer func() { nop(); t.v = <-c }(); return t.v }

func main() {
	o, t := one[int]{1}, two[int]{2}
	c := make(chan int, 2)
	c <- 3
	c <- 4
	fmt.Println(o.par(c), t.par(c), o.v, t.v)
	fmt.Printf("%T %T\n", (*one[int]).par, (*two[int]).par)
}
