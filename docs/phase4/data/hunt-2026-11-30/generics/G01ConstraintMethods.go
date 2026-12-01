package main

import "fmt"

type Stringish interface {
	~int | ~string
	String() string
}

type ID int

func (i ID) String() string { return fmt.Sprintf("ID(%d)", int(i)) }

type Name string

func (n Name) String() string { return "Name:" + string(n) }

func Show[T Stringish](xs ...T) []string {
	var out []string
	for _, x := range xs {
		out = append(out, x.String())
	}
	return out
}

func Sum[T interface {
	~int
	String() string
}](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

func main() {
	fmt.Println(Show(ID(1), ID(2)))
	fmt.Println(Show(Name("a"), Name("b")))
	s := Sum([]ID{1, 2, 3})
	fmt.Println(s, s.String(), int(s))
	fmt.Printf("%v %d %s %T\n", s, s, s, s)
}
