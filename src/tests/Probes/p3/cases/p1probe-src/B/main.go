// P3 probe B: comparable reached through a named interface that holds only comparable.
package main

import "fmt"

type Cmp interface{ comparable }

func viaIface[T interface {
	~*int
	Cmp
}](p T) bool {
	return p == nil
}

func main() {
	x := 1
	fmt.Println(viaIface(&x), viaIface[*int](nil))
}
