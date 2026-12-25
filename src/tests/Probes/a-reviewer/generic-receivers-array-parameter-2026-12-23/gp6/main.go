// A generic type and a plain type that only share a method name, where the plain one takes no array at all.
package main

import "fmt"

type list[V any] struct{ v V }

type plain struct{ n int }

func nop() {}

func (l *list[V]) set(a [2]V) V   { defer nop(); l.v = a[1]; return a[0] }
func (p *plain) set(s []int) int  { defer nop(); p.n = len(s); return p.n }
func (l *list[V]) add(a [2]V) V   { defer nop(); l.v = a[1]; return a[0] }
func (p *plain) add(s string) int { p.n += len(s); return p.n }

func free(n int) int { return n + 1 }

func main() {
	l, p := &list[int]{}, &plain{}
	fmt.Println(l.set([2]int{1, 2}), p.set([]int{1, 2, 3}), l.add([2]int{4, 5}), p.add("ab"), l.v, p.n)
	fmt.Printf("%T %v\n", free, free(1))
}
