package main

import (
	"fmt"

	goabnf "github.com/pandatix/go-abnf"
)

func main() {
	g, err := goabnf.ParseABNF([]byte("a = 1*DIGIT \"x\" [CHAR]\r\n"))
	fmt.Println(err)
	fmt.Println(g)
	ok, err := g.IsValid("a", []byte("12xq"))
	fmt.Println(ok, err)
}
