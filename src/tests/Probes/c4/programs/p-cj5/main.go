package main

import "fmt"

const n = 4

func main() {
	{
		const (
			X = n + 1
			n = 7
		)
		fmt.Println(X, n)
	}
	m := 3
	{
		x := m
		m := x + 1
		fmt.Println(m)
	}
	{
		y := n
		n := y + 1
		fmt.Println(n)
	}
}
