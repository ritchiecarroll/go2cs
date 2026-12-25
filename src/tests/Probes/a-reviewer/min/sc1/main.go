package main

import "fmt"

func main() {
	x := 1
	{
		x := func() int {
			x = 5
			return 7
		}()
		fmt.Println(x)
	}
	fmt.Println(x)
}
