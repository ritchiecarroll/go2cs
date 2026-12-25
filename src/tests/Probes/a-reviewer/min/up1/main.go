package main

import "fmt"

type Kind uint8
type Dur int64

func main() {
	var k Kind = 3
	var d Dur = -5
	fmt.Printf("%T %v %T %v\n", +k, +k, +d, +d)
	var x any = +k
	fmt.Printf("%T\n", x)
	e := +k
	e += 255
	fmt.Printf("%T %v\n", e, e)
	g := +k + 254
	fmt.Printf("%T %v\n", g, g)
	h := []any{+k, -k, ^k, +d}
	fmt.Printf("%T %T %T %T\n", h[0], h[1], h[2], h[3])
	switch any(+k).(type) {
	case Kind:
		fmt.Println("Kind")
	default:
		fmt.Println("other")
	}
}
