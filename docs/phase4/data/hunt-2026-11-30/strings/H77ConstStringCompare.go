package main

import "fmt"

const A = "apple"
const B = "banana"

func main() {
	fmt.Println("a" < "b", "a" == "a", "b" >= "a")
	if A < B {
		fmt.Println("A<B")
	}
	c := A > B
	fmt.Println(c)
	const d = "x" != "y"
	fmt.Println(d)
	s := "m"
	fmt.Println(s < "n", "n" > s)
}
