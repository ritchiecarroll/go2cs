package main

import "fmt"

func test(name string, v bool) bool {
	fmt.Print(" test:", name)
	return v
}

func two(n int) {
	switch {
	case n > 0:
		fmt.Print(" a")
		fallthrough
	case n > 10:
		fmt.Print(" b")
	case n > -5:
		fmt.Print(" c")
	}
	fmt.Println()
}

func tests(n int) {
	switch {
	case test("a", n > 0):
		fmt.Print(" a")
		fallthrough
	case test("b", n > 10):
		fmt.Print(" b")
	case test("c", n > -5):
		fmt.Print(" c")
	}
	fmt.Println()
}

func tagged(n int) {
	switch n {
	case 1:
		fmt.Print(" a")
		fallthrough
	case 2:
		fmt.Print(" b")
	case 3:
		fmt.Print(" c")
	default:
		fmt.Print(" d")
	}
	fmt.Println()
}

func grade(score int) string {
	s := ""
	switch {
	case score >= 90:
		s += "honors "
		fallthrough
	case score >= 60:
		s += "pass"
	case score >= 40:
		s += "retake"
	default:
		s += "fail"
	}
	return s
}

func main() {
	two(1)
	two(20)
	tests(1)
	tagged(1)
	fmt.Println(grade(95), "/", grade(70), "/", grade(50), "/", grade(10))
}
