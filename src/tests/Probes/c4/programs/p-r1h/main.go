package main

import "fmt"

type T struct{ m map[string]int }

func lookup(k any) string {
	switch k {
	case "a", "b"[0:]:
		return "ab"
	case 1:
		return "one"
	}
	return "none"
}

func count(i int) int {
	n := 0
	switch "abc"[i:] {
	case "abc", "ab":
		n++
	case "bc":
		n += 10
	default:
		n += 100
	}
	switch s := "abc"[i:]; s {
	case "c":
		n += 1000
	}
	switch "abc" {
	default:
		n += 20000
	case "ABC":
		n = -1
	}
loop:
	for {
		switch "abc"[i:] + "" {
		case "abc":
			break loop
		case "bc":
			i = 0
			continue
		case "c":
			i--
			continue loop
		}
		break
	}
	switch "a" {
	case func() string { return "a" }():
		n += 300000
	}
	switch "k"[0:] {
	case "k":
		switch "z" {
		case "z":
			n += 1000000
		}
	}
	return n
}

func gen[S ~string](s S) string {
	switch s {
	case S("abc"[1:]):
		return "bc"
	case "abc":
		return "abc"
	}
	return "?"
}

func main() {
	fmt.Println(lookup("a"), lookup("b"), lookup(1), lookup(nil))
	for i := range 4 {
		fmt.Println(count(i))
	}
	fmt.Println(gen("bc"), gen("abc"), gen("x"))
	x := []struct{ s string }{{"abc"[1:]}, {s: "abc"[2:]}}
	fmt.Println(x, x[0] == struct{ s string }{"abc"[1:]})
}
