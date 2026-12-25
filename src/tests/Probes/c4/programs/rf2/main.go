package main

import "fmt"

func seq(yield func(int) bool) { yield(1); yield(2) }

func main() {
	var x int
	func() {
		defer func() { fmt.Println(recover()) }()
		for x = range seq {
			break
		}
	}()
	fmt.Println(x)
	c := make(chan int, 4)
	func() {
		defer func() { fmt.Println(recover()) }()
		for x = range seq {
			c <- x
			break
		}
	}()
	fmt.Println(x)
}
