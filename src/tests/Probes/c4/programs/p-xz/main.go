package main

import "fmt"

func main() {
	fmt.Println(fmt.Sprint(func() (int, string) { return 1, "x" }()))
}
