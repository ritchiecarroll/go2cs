package main

import "fmt"

type Stringish interface {
	~int | ~string
	String() string
}

type ID int

func (i ID) String() string { return fmt.Sprintf("ID(%d)", int(i)) }

func Show[T Stringish](x T) string { return x.String() }

func main() {
	fmt.Println(Show(ID(4)))
}
