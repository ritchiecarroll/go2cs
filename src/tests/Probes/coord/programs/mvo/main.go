package main

import "fmt"

func i(k int) int { fmt.Println("i", k); return k }

func pair(k int) (int, int) { fmt.Println("pair", k); return k, k + 1 }

func vs(v ...int) int { fmt.Println("vs", v); return len(v) }

func add(a, b int) int { fmt.Println("add", a, b); return a + b }

func b(k int) bool { fmt.Println("b", k); return k%2 == 0 }

func main() {
	fmt.Println(i(1), vs(pair(2)), i(3))
	x := i(4) + add(pair(5))
	m := map[int]int{}
	m[i(6)] = vs(pair(7))
	fmt.Println(x, m)
	if b(1) && vs(pair(8)) > 0 {
		fmt.Println("in")
	}
	fmt.Println(b(2) || add(pair(9)) > 0)
	for k := 0; k < add(pair(1)) && b(k); k++ {
		fmt.Println("round", k)
	}
	switch i(5) {
	case add(pair(2)):
		fmt.Println("five")
	}
}
