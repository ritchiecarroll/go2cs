package main

import (
	"fmt"
	"strconv"
)

type ID int

func (i ID) String() string { return "id" + strconv.Itoa(int(i)) }

type P struct{ n int }

func (p *P) String() string { return "p" + strconv.Itoa(p.n) }

func Describe[T any](v T) string {
	if s, ok := any(v).(fmt.Stringer); ok {
		return s.String()
	}
	return "plain"
}

func DescribePtr[T any](v *T) string {
	if s, ok := any(v).(fmt.Stringer); ok {
		return s.String()
	}
	return "plain"
}

func main() {
	fmt.Println(Describe(ID(3)), Describe(4), Describe(&P{5}))
	fmt.Println(DescribePtr(&P{6}), DescribePtr(new(int)))
}
