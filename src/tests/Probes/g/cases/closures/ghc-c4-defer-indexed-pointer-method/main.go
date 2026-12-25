// C4: a deferred pointer-method call through an array element of a value parameter (or receiver, or named result)
// does not compile (CS0103, an undeclared box).
package main

import "fmt"

type Inner struct{ hits int }

func (i *Inner) Add(k int) { i.hits += k }

type SA struct{ arr [2]Inner }

func param(v SA) {
	defer func() { fmt.Println("end", v.arr[0].hits) }() // Go: 3
	defer v.arr[0].Add(3)
}

func main() { param(SA{}) }
