package main

import "fmt"

func main() {
	len := func(s string) int { return 42 }
	fmt.Println(len("abc"))
	{
		true := false
		fmt.Println(true)
	}
	cap := 7
	new := "new"
	copy := []int{1}
	append := 3
	nil := 0
	fmt.Println(cap, new, copy, append, nil)
	type int = string
	var x int = "str"
	fmt.Println(x)
	iota := 5
	fmt.Println(iota)
	string := 9
	fmt.Println(string)
	error := "e"
	fmt.Println(error)
	{
		min, max := 1, 2
		fmt.Println(min, max)
	}
	fmt.Println(min(3, 1), max(3, 1))
}
