package main

import "fmt"

func main() {
	switch "ab" {
	case "ab":
		fmt.Println("yes")
	default:
		fmt.Println("no")
	}
	s := "abc"[1:]
	var a any = "xyz"[:2]
	fmt.Println(s, a)
}
