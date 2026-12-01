package main

import "fmt"

func classify(n int) []string {
	var out []string
	switch {
	case n < 0:
		out = append(out, "neg")
		fallthrough
	case n == 0:
		out = append(out, "zero-or-below")
		fallthrough
	case n < 10:
		out = append(out, "small")
	case n < 100:
		out = append(out, "medium")
		fallthrough
	default:
		out = append(out, "default")
	}
	return out
}

func tagged(s string) {
	switch x := len(s); x {
	case 0:
		fmt.Println("empty")
		fallthrough
	case 1, 2:
		fmt.Println("short", x)
		fallthrough
	case 3:
		fmt.Println("three-ish", x)
	case 4:
		fmt.Println("four")
		fallthrough
	default:
		fmt.Println("default", x)
	}
}

func main() {
	for _, n := range []int{-5, 0, 5, 50, 500} {
		fmt.Println(n, classify(n))
	}
	for _, s := range []string{"", "a", "abc", "abcd", "abcdefg"} {
		tagged(s)
	}
	// default in the middle, fallthrough out of default
	for _, n := range []int{1, 2, 3} {
		switch n {
		case 1:
			fmt.Println("one")
		default:
			fmt.Println("def", n)
			fallthrough
		case 3:
			fmt.Println("three-or-fell", n)
		}
	}
	// evaluation order of case expressions stops at first match
	calls := 0
	f := func(v int) int { calls++; return v }
	switch 2 {
	case f(1), f(2), f(3):
		fmt.Println("matched, calls", calls)
	}
}
