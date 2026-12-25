package main

import "fmt"

func main() {
	defer func(s string) int { fmt.Println(s); return 1 }("d")
	fmt.Println("m")
}
