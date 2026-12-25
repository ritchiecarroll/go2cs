// P3 probe E: the comparable constraint used for its own purpose beside the nil compare.
package main

import "fmt"

type IntPtr *int

func same[T interface {
	~*int
	comparable
}](a, b T) bool {
	return a == b && a != nil
}

func main() {
	x, y := 1, 1
	var ip IntPtr = &x
	fmt.Println(same(&x, &x), same(&x, &y), same(ip, ip), same[*int](nil, nil))
}
