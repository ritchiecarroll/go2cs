// SwitchStringLiteralTag guards a switch whose tag is a string literal or a slice of one: `switch "abc"[:n] { case "ab": }`.
// The tag renders as a UTF-8 span, and C#'s `==` on two spans compares their addresses, not their bytes, so no case
// matched and the switch fell to its default. The tag is cast to @string, whose `==` compares bytes.
package main

import "fmt"

const digits = "0123456789"

type label string

func suffix(n int) string {
	switch "fast|slow|off"[n:] {
	case "off":
		return "off"
	case "slow|off", "low|off":
		return "slow"
	}
	return "other"
}

func main() {
	n := 2
	s := "abc"

	switch "abc"[:n] {
	case "x":
		fmt.Println("x")
	case "ab":
		fmt.Println("sliced: match")
	default:
		fmt.Println("sliced: none")
	}
	fmt.Println(suffix(0), suffix(5), suffix(6), suffix(10))

	// Fallthrough takes the other form of the switch.
	switch "héllo"[1:3] {
	case "é":
		fmt.Println("fallthrough: match")
		fallthrough
	case "l":
		fmt.Println("fallthrough: next")
	default:
		fmt.Println("fallthrough: none")
	}

	// A label that is a slice, a variable, or both sides at once.
	switch "abc"[1:] {
	case s[1:]:
		fmt.Println("variable label: match")
	default:
		fmt.Println("variable label: none")
	}
	switch "abc"[:n] {
	case "xab"[1:], "z":
		fmt.Println("sliced label: match")
	default:
		fmt.Println("sliced label: none")
	}

	// A whole literal, a concatenation, a slice of a slice, and a slice of a concatenation.
	switch "abc" {
	case "abcd"[:n+1]:
		fmt.Println("whole: match")
	default:
		fmt.Println("whole: none")
	}
	switch "ab" + "c" {
	case "abcd"[:n+1]:
		fmt.Println("concatenation: match")
	default:
		fmt.Println("concatenation: none")
	}
	switch "abcdef"[1:][:n] {
	case "bc":
		fmt.Println("slice of a slice: match")
	default:
		fmt.Println("slice of a slice: none")
	}
	switch ("ab" + "cd")[n:] {
	case "cd":
		fmt.Println("slice of a concatenation: match")
	default:
		fmt.Println("slice of a concatenation: none")
	}

	// The tags that were already right.
	switch digits[:n] {
	case "01":
		fmt.Println("constant name: match")
	}
	switch s[:n] {
	case "abc"[:n]:
		fmt.Println("variable: match")
	}
	switch label("abc"[:n]) {
	case "ab":
		fmt.Println("defined type: match")
	}
	switch t := "abc"[n:]; t {
	case "c":
		fmt.Println("declared: match")
	}
	switch "a" + "bc"[:n] {
	case "abc":
		fmt.Println("sliced operand: match")
	}
	switch "abc"[n] {
	case 'c':
		fmt.Println("byte: match")
	}
}
