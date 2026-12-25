package main

import "fmt"

func pair() (int, int) { return 1, 2 }
func sum(a, b int) int { return a + b }

func main() {
	b := []byte("k")
	m := map[string]int{}
	m[string(b)] += sum(pair())
	fmt.Println(m)
	x := 5
	p := &x
	inc := func() int { *p = 7; return 1 }
	m[string(b)] += x + inc()
	fmt.Println(m)
}
