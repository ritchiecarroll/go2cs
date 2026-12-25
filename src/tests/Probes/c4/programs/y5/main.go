package main

import (
	"fmt"

	"example.com/y5/lib"
)

type id int

func (i id) String() string { return fmt.Sprintf("id%d", int(i)) }

func main() { fmt.Println(lib.SumOf(id(2), id(5)).Sum) }
