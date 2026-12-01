package main

import "fmt"

type Name string

const C = "m"
const NC Name = "m"

func main() {
	v := "m"
	w := "n"
	fmt.Println(v < "n", "n" > v, v < w, v <= C, C >= v, C < w)
	fmt.Println(v == "m", "m" == v, v != C, C == C)
	var n Name = "k"
	fmt.Println(n < NC, n < "z", "a" < n, NC > n, n == "k")
	s := v + "x" + C + w
	s += "!"
	s += C
	fmt.Println(s, len(s))
	t := C + "y"
	fmt.Println(t, C+C)
	b := v+"a" < "mb"
	fmt.Println(b, v+w == "mn", (v+w)[1])
	m := map[string]int{C: 1, "n": 2}
	fmt.Println(m[v], m[C+""], m["n"])
	switch {
	case v < w:
		fmt.Println("tagless lt")
	}
	switch v {
	case C:
		fmt.Println("const case")
	}
}
