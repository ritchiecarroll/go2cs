package main

import (
	"fmt"

	"P3NB3/lib"
)

func local(k lib.Kind, i, j int) lib.Kind { return k && i >= j || !k && i < 0 }

func main() {
	fmt.Println(lib.In(lib.Upper, 2, 1), lib.In(lib.Upper, 1, 2), lib.In(lib.Lower, 1, 2), lib.In(lib.Lower, 2, 1))
	fmt.Println(local(lib.Upper, 2, 2), local(lib.Upper, 1, 2), local(lib.Lower, -1, 0), local(lib.Lower, 1, 0))
}
