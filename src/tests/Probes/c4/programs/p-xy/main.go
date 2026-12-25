package main

import "fmt"

func two() (int, string) { return 1, "x" }

func main() {
	func(yield func(any, any)) { yield(two()) }(func(x, y any) { fmt.Println(x, y) })
}
