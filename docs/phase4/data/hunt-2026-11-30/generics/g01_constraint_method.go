package main

import (
	"fmt"
	"strconv"
)

type Stringer interface{ String() string }

type Num interface {
	~int | ~int64
	Stringer
}

type MyInt int

func (m MyInt) String() string { return "MyInt(" + strconv.Itoa(int(m)) + ")" }

type Big int64

func (b Big) String() string { return fmt.Sprintf("Big<%d>", int64(b)) }

func Describe[T Num](xs ...T) string {
	var total T
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += ","
		}
		s += x.String()
		total += x
	}
	return s + " total=" + total.String()
}

func main() {
	fmt.Println(Describe[MyInt](1, 2, 3))
	fmt.Println(Describe(Big(10), Big(-4)))
	fmt.Println(Describe[MyInt]())
}
