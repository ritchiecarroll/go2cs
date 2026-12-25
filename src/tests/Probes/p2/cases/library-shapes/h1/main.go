package main

import (
	"fmt"

	"example.com/probe/b"
)

type StatementBuilder b.Builder

type SelectBuilder b.Builder

func (s StatementBuilder) Select() SelectBuilder { return SelectBuilder(s) }

func main() {
	s := StatementBuilder{N: 3}
	fmt.Println(s.Select().N)
}
