package main

import (
	"fmt"
	"ifd/a"
	"ifd/b"
)

func main() {
	for i, ok := range b.Show(a.V(), a.Nil(), a.Ret(), a.Dir(), a.Variadic()) {
		fmt.Println(i, ok)
	}
	fmt.Println(b.Slice(a.Slice()))
}
