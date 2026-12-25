package main

import "fmt"

type Size int

func main() {
	const big Size = 1 << 40
	m := map[any]string{big: "x"}
	fmt.Printf("%T %v %q %q\n", any(big|1), any(big), m[big], m[(big|1)&^1])
}
