// P3 probe H: the disclosed mixed nilable type set.
package main

import "fmt"

func mixed[T ~*int | ~[]int](p T) bool { return p == nil }

func main() {
	x := 1
	fmt.Println(mixed(&x), mixed[*int](nil), mixed([]int{1}), mixed[[]int](nil))
}
