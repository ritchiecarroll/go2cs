package main

import (
	"fmt"
	"strconv"
)

type Stringer interface{ String() string }

type ID int

func (i ID) String() string { return "id" + strconv.Itoa(int(i)) }

type Name struct{ s string }

func (n Name) String() string { return "name:" + n.s }

func Names[T Stringer](xs []T) []string {
	f := T.String
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Apply[T fmt.Stringer](x T) string { return T.String(x) }

func main() {
	fmt.Println(Names([]ID{1, 2}), Names([]Name{{"a"}}))
	fmt.Println(Apply(ID(7)), Apply(Name{"b"}))
}
