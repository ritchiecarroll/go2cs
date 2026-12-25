// Local types named like builtin types.
package main

import "fmt"

func main() {
	type error struct{ msg int }
	type any = float64
	type string []byte
	type int bool
	type bool uint8
	var e error = error{4}
	var a any = 2.5
	s := string("ab")
	var i int = 1 < 2
	var b bool = 200
	fmt.Println(e.msg, a, s, len(s), i, b, fmt.Sprintf("%T %T %T %T", e, a, i, b))
}
