package main

import "fmt"

const n = 2
const f = 2.5
const g = 1.5
const r = 'a'
const h = 97.5

func main() {
	fmt.Println(n == f, f == n, n < f, f > n, n != f, n > g, g < n, n >= f, r == h, h > r, r < h)
	fmt.Println(n+1 == f, n*2 > f+1.9, n < 2.5, 2.5 > n, n == 2.5)
	if n < f {
		fmt.Println("less")
	}
}
