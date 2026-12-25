package main

import (
	"fmt"

	"example.com/gie2/lib"
)

type D1 lib.B1
type D2 lib.B2
type D3 lib.B3
type D4 lib.B4
type D5 lib.B5
type D6 lib.B6
type D7 lib.B7
type D8 lib.B8

func main() {
	fmt.Println(1, D1(lib.N1()).Get())
	fmt.Println(2, D2(lib.N2()).Get())
	fmt.Println(3, D3(lib.N3()).Get())
	fmt.Println(4, D4(lib.N4()).Get())
	fmt.Println(5, D5(lib.N5()).Get())
	fmt.Println(6, D6(lib.N6()).Get())
	fmt.Println(7, D7(lib.N7()).Get())
	fmt.Println(8, D8(lib.N8()).Get())
}
