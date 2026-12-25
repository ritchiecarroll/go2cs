// P3 probe D: any beside the pointer term.
package main

import "fmt"

func anyToo[T interface {
	~*int
	any
}](p T) bool {
	return p == nil
}

func main() {
	x := 1
	fmt.Println(anyToo(&x), anyToo[*int](nil))
}
