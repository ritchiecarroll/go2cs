package main

import "fmt"

func main() {
	x := 1
	{
		x := func() int {
			x = 2
			return 3
		}
		fmt.Println(x())
	}
	fmt.Println(x)
}
