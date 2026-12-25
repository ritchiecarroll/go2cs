// The same without a defer (the receiver is not a box), and with a value receiver.
package main

import "fmt"

type list[V any] struct{ v V }

func (l *list[V]) set(a [2]V) V { l.v = a[1]; return a[0] }
func (l list[V]) get(a [3]V) V  { return a[2] }

type S struct{ list[int] }

type P struct{ *list[string] }

func free(n int) int { return n + 1 }

func main() {
	var s S
	p := P{&list[string]{}}
	fmt.Println(s.set([2]int{1, 2}), s.v, p.set([2]string{"a", "b"}), p.v, s.get([3]int{2: 9}), p.get([3]string{2: "z"}))
	fmt.Printf("%T %v\n", free, free(1))
}
