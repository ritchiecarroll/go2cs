package main

import "fmt"

func calls(s string, v bool) bool { fmt.Print(s, " "); return v }

func num(s string, v int) int { fmt.Print(s, " "); return v }

// default in the middle, falling into a case that matches by itself.
func a(x int) {
	switch {
	case x == 0:
		fmt.Print("zero ")
	default:
		fmt.Print("default ")
		fallthrough
	case x > 5:
		fmt.Print("big ")
	}
	fmt.Println(x)
}

func b(x int) {
	switch true {
	case calls("A", x == 0):
		fmt.Print("zero ")
	default:
		fmt.Print("default ")
		fallthrough
	case calls("B", x > 5):
		fmt.Print("big ")
	}
	fmt.Println(x)
}

func c(x int) {
	switch x & 3 {
	case 0:
		fmt.Print("zero ")
	default:
		fmt.Print("default ")
		fallthrough
	case 2:
		fmt.Print("two ")
	case 3:
		fmt.Print("three ")
	}
	fmt.Println(x)
}

func d(x int) {
	switch x {
	default:
		fmt.Print("default ")
		fallthrough
	case num("C", 1), num("D", 2):
		fmt.Print("one-two ")
		fallthrough
	case num("E", 3):
		fmt.Print("three ")
	case num("F", 4):
		fmt.Print("four ")
	}
	fmt.Println(x)
}

// default in the middle without a fallthrough.
func e(x int) {
	switch {
	case x == 0:
		fmt.Print("zero ")
	default:
		fmt.Print("default ")
	case x > 5:
		fmt.Print("big ")
	}
	fmt.Println(x)
}

func f(x int) {
	switch {
	case x == 0:
		fmt.Print("zero ")
		fallthrough
	default:
		fmt.Print("default ")
	case x > 5:
		fmt.Print("big ")
	}
	fmt.Println(x)
}

func g(s string) {
	switch s {
	default:
		fmt.Print("default ")
		fallthrough
	case "a", "b":
		fmt.Print("ab ")
	case "c":
		fmt.Print("c ")
	}
	fmt.Println(s)
}

func main() {
	for x := range 8 {
		a(x)
		b(x)
		c(x)
		d(x)
		e(x)
		f(x)
	}
	for _, s := range []string{"a", "b", "c", "d"} {
		g(s)
	}
}
