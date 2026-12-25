package main

import (
	"fmt"

	"example.com/acc2/lib"
)

func main() {
	p := lib.New()
	fmt.Println(p, p.Start())
}
