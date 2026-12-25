package main

import "fmt"

func main() {
	func() {
		defer func() (int, string) {
			defer func() { fmt.Println("inner") }()
			return 1, "x"
		}()
	}()
	fmt.Println("main")
}
