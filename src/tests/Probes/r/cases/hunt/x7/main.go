package main

import (
	"fmt"

	"example.com/x7/at"
	"example.com/x7/lib"
)

func main() {
	a := at.At{1, 2}
	p := lib.Pos{Name: "n", Start: a}
	p.End = at.At{3, 4}
	fmt.Println(p.Name, p.Start.Line, p.Start.Col, p.End)
	a.Line = 9
	fmt.Println(p.Start.Line)
}
