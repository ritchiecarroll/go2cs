package main

import "fmt"

func main() {
	x := struct{ A [2]int }{[2]int{1, 2}}
	f := func(v struct{ A [2]int }) func(int) struct{ A [2]int } {
		return func(int) struct{ A [2]int } {
			o := v
			v.A[1] = 101
			return o
		}
	}(x)
	fmt.Println(f(0), x)
}
