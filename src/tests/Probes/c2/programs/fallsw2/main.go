package main

import "fmt"

func price(age int, member bool) string {
	s := ""
	switch {
	case age < 6:
		s += "free"
	case member:
		s += "gift "
		fallthrough
	case age < 18:
		s += "half"
	case age < 200:
		s += "full"
	}
	return s
}

func test(name string, v bool) bool {
	fmt.Print(" ", name)
	return v
}

func tests() {
	switch {
	case test("a", true):
	case test("b", false):
		fallthrough
	case test("c", false):
	case test("d", false):
	}
	fmt.Println()
}

func tagged(n int) {
	switch n {
	case 1:
		fmt.Print("one")
	case 2:
		fmt.Print("two ")
		fallthrough
	case 3:
		fmt.Print("three")
	default:
		fmt.Print("other")
	}
	fmt.Println()
}

func main() {
	fmt.Println(price(3, false), price(3, true), price(30, true), price(12, false), price(30, false))
	tests()
	tagged(1)
	tagged(2)
}
