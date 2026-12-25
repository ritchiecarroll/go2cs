// P3 probe C: an alias of comparable.
package main

import "fmt"

type CmpAlias = comparable

func alias[T interface {
	~*int
	CmpAlias
}](p T) bool {
	return p == nil
}

func main() {
	x := 1
	fmt.Println(alias(&x), alias[*int](nil))
}
