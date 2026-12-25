// A package-level type named any, and ones named string and int.
package main

import "fmt"

type any struct{ v int }
type string []byte
type int float64

func show(a any, s string, i int) (r []interface{}) {
	return []interface{}{a.v, len(s), i / 2}
}

func main() {
	a := any{5}
	s := string("abc")
	var i int = 5
	fmt.Println(a, s, i, show(a, s, i), fmt.Sprintf("%T %T %T", a, s, i))
}
