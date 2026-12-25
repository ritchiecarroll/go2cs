package main

import "fmt"

func main() {
	defer func() (int, string) {
		fmt.Println("deferred")
		return 1, "x"
	}()
	fmt.Println("main")
}
