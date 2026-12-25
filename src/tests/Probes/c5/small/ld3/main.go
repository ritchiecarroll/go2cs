package main

import "fmt"

func main() {
	for x, i := "a", 0; i < 3; i++ {
		f := func() string { return x }
		x += "b"
		fmt.Println(f(), i)
	}
	for i, _ := 0, 1; i < 2; i++ {
		fmt.Println(i)
	}
}
