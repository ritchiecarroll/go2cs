package main

import "fmt"

func main() {
	const X = 2
	{
		const (
			A    = iota
			iota = iota
			B
			C
		)
		fmt.Println(A, iota, B, C)
	}
	x := 3
	{
		const x = x0
		fmt.Println(x)
	}
	fmt.Println(X, x)
}

const x0 = 9
