package main

import "fmt"

type I int

func (i I) Show() string { return fmt.Sprint("I", int(i)) }

type J int

func (j J) Show() string { return fmt.Sprint("J", int(j)) }

func toParam[T interface {
	~int
	Show() string
}, U interface {
	~int
	Show() string
}](v T) U {
	return U(v)
}

func main() {
	fmt.Println(toParam[I, J](I(7)).Show())
}
