package main

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
)

func main() {
	s := antlr.NewIntervalSet()
	fmt.Println(s.String())
	in := antlr.NewInputStream("a+b")
	fmt.Println(in.Size(), in.GetText(0, 2))
}
