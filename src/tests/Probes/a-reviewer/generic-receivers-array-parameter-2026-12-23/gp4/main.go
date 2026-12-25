// ONE generic type with a pointer method that takes an array, and a struct that embeds it and so promotes the method.
package main

import "fmt"

type list[V any] struct{ v V }

func nop() {}

func (l *list[V]) set(a [2]V) V { defer nop(); l.v = a[1]; return a[0] }

type S struct{ list[int] }

type P struct{ *list[string] }

func free(n int) int { return n + 1 }

func main() {
	var s S
	p := P{&list[string]{}}
	fmt.Println(s.set([2]int{1, 2}), s.v, p.set([2]string{"a", "b"}), p.v)
	fmt.Printf("%T %v\n", free, free(1))
}
