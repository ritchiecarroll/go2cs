package main

import "fmt"

func main() {
	func(vals ...int) {
		see := func() int { return vals[0] }
		q := see()
		fmt.Println(vals, q)
	}(1, 2)
}
