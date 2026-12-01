package main

import (
	"fmt"
	"strconv"
)

type num int

func (n num) String() string { return "#" + strconv.Itoa(int(n)) }

func All[T fmt.Stringer](xs []T) []string {
	f := T.String
	var r []string
	for _, x := range xs {
		r = append(r, f(x))
	}
	return r
}

func Bound[T fmt.Stringer](x T) func() string { return x.String }

func main() {
	fmt.Println(All([]num{1, 2}))
	g := Bound(num(7))
	fmt.Println(g())
}
