package main

import "fmt"

type B bool

// dbl: a one-line raw string with a quote before a backslash renders `@"a""\"`.
func dbl(f B, s, t string) B { return f && (s+`a"\`) != ("x\"y"+t) }

// vfirst: one-line raw strings that begin with a quote render `@"""q"`.
func vfirst(f B, s, t string) B { return f && (s+`"q`) != (`"r`+"z\""+t) }

// whole: an operand that is one parenthesized group, with such a string in it.
func whole(f B, s string) B { return f && (s == `"q`) }

type holder struct{ mss map[string][]int }

func main() {
	fmt.Println(dbl(true, "", ""), dbl(true, "x\"y", "a\"\\"), dbl(false, "", ""))
	fmt.Println(vfirst(true, "", ""), vfirst(true, "\"rz\"", "\"q"), vfirst(false, "", ""))
	fmt.Println(whole(true, "\"q"), whole(true, "q"))

	// An element box whose slice is reached through a string key, after a name outside ASCII.
	π := map[string][]int{"a)b": {1, 2}, `c\`: {3, 4}}
	p := &π["a)b"][1]
	*p = 7
	q := &π[`c\`][0]
	*q = 9
	fmt.Println(π["a)b"], π[`c\`])

	h := &holder{mss: map[string][]int{"a,b": {5, 6}}}
	r := &h.mss["a,b"][1]
	*r = 8
	fmt.Println(h.mss["a,b"])

	// The same through a variable the converter renames.
	key := map[string]int{"k)": 1}
	string := map[int][]int{1: {10, 11}}
	u := &string[key["k)"]][0]
	*u = 12
	fmt.Println(string[1])
}
