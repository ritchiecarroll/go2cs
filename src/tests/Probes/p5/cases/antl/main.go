package main

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
)

func main() {
	s := antlr.NewInputStream("a + b")
	fmt.Println(s.Size(), s.GetText(0, 2))
}
