// Type parameters named any and string.
package main

import "fmt"

func tp[any comparable, string interface{}](a any, b string) (any, string) { return a, b }

func main() {
	a, b := tp(1, "s")
	c, d := tp[float64, []int](2.5, nil)
	fmt.Println(a, b, c, d == nil)
}
