package main

import "fmt"

type id int

func (i id) String() string { return fmt.Sprint("id", int(i)) }

type text interface {
	~int | ~int64 | ~string
	String() string
}

func less[T text](a, b T) bool { return a < b }

func main() { fmt.Println(less(id(1), id(2))) }
