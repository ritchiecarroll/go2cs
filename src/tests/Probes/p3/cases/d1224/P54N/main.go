// Generic structs without methods, with type parameters named like C# keywords.
package main

import "fmt"

type cell[object any] struct {
	v    object
	next *cell[object]
}

type kv[in comparable, out any] struct {
	k in
	v out
}

func main() {
	c := cell[int]{v: 1, next: &cell[int]{v: 2}}
	k := kv[string, float64]{"a", 1.5}
	fmt.Println(c.v, c.next.v, k.k, k.v)
	fmt.Printf("%+v %T\n", k, c)
}
