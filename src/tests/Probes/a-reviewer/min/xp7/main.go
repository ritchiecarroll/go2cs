package main

import (
	"fmt"

	"xp7/lib"
)

func main() {
	fmt.Println(lib.Run())
	b := &lib.Base{}
	fmt.Println("func", lib.Mark(b), b.Sum)
	fmt.Println("constructor", lib.NewHolder(b).Twice(), b.Sum)
	fmt.Println("literal", lib.Holder[*lib.Base]{V: b}.Bump(), b.Sum)
}
