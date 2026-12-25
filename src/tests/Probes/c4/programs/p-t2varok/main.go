package main

import "fmt"

func g() (int, int)    { return 1, 2 }
func f(a, b int) int   { return a + b }

func main() {
	m := map[int]string{3: "x"}
	var y, ok = m[f(g())]
	fmt.Println(y, ok)
}
