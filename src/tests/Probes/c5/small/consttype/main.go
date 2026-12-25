package main

import "fmt"

const bb byte = 3
const nm Name = "nm"

type Name string

func gen[T any](v T) string { return fmt.Sprintf("%T", v) }
func main() {
	fmt.Printf("%T %T\n", any(uint8(3)+1), any(bb+1))
	fmt.Println(gen(uint16(1)+1), gen(nm+"y"))
}
