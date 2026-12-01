package main

import "fmt"

const C = "c d"

// a comment with a separator inside it
func main() {
	a := "x y zw"
	b := `raw one`
	c := `raw "quoted" two`
	r := ' '
	var bs = []byte("bs")
	fmt.Println(len(a), len(b), len(c), r, len(bs), len(C), a == "x\u2028y\u2029z\u0085w") /* tail comment */
	switch a {
	case "x y":
		fmt.Println("no")
	}
	fmt.Printf("%q %q\n", b, c)
}
