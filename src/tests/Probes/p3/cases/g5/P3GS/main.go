package main

import "fmt"

type count int
type wave complex128
type ratio float64

func (c count) String() string { return fmt.Sprintf("count(%d)", int(c)) }

const seven = 7

func describe(v any) string { return fmt.Sprintf("%T %v", v, v) }
func kind(v any) string     { return fmt.Sprintf("%T", v) }

func main() {
	sum := func() count { return 1 + 2 }
	fmt.Println("sum", describe(sum()), kind(sum))
	shift := func() count { return 1 << 3 }
	fmt.Println("shift", describe(shift()), kind(shift))
	scaled := func() count { return seven * 2 }
	fmt.Println("constant times literal", describe(scaled()), kind(scaled))
	paren := func() count { return (4) }
	fmt.Println("parenthesized", describe(paren()), kind(paren))
	char := func() count { return 'a' + 1 }
	fmt.Println("rune plus one", describe(char()), kind(char))
	half := func() ratio { return 1 / 2.0 }
	fmt.Println("quotient", describe(half()), kind(half))
	img := func() wave { return 2i }
	fmt.Println("imaginary", describe(img()), kind(img))
	two := func(b bool) count {
		if b {
			return 1
		}
		return seven
	}
	fmt.Println("literal and constant", describe(two(true)), describe(two(false)), kind(two))
}
