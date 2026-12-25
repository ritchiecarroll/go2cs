package main

import (
	"cmp"
	"fmt"
)

type id int

func (i id) String() string { return fmt.Sprint("id", int(i)) }

type text interface {
	cmp.Ordered
	fmt.Stringer
}

func less[T text](a, b T) bool { return a < b }

func main() { fmt.Println(less(id(1), id(2))) }
