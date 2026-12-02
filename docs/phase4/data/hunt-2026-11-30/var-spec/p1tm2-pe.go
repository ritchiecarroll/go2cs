package main

import "fmt"

func pair() (int, int) { return 1, 2 }

func main() {
	var t, u = pair() // c
	var a, b int      // d
	var x, y = 3, 4   // e
	fmt.Println(t, u, a, b, x, y)
}
