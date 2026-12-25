package main

import "fmt"

func do(f func()) int { f(); return 1 }
func main() {
	x := 0
	{
		x := do(func() { x = 5 })
		fmt.Println(x)
	}
	fmt.Println(x)
}
