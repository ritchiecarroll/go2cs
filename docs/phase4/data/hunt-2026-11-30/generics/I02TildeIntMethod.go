package main

import "fmt"

type ID int

func (i ID) String() string { return fmt.Sprintf("ID(%d)", int(i)) }

type IntStringer interface {
	~int
	String() string
}

func Sum[T IntStringer](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

func main() {
	s := Sum([]ID{1, 2, 3})
	fmt.Println(s, s.String())
}
