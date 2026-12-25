package main

import "fmt"

func one(yield func(int) bool) { yield(1) }

func plain() {
	defer func() { fmt.Println("  outer", recover()) }()
	defer func() {
		for range one {
			fmt.Println("  in the loop body", recover())
		}
	}()
	panic("plain")
}

func withDefer() {
	defer func() { fmt.Println("  outer", recover()) }()
	defer func() {
		for range one {
			defer fmt.Println("  deferred")
			fmt.Println("  in the loop body", recover())
		}
	}()
	panic("withDefer")
}

func main() {
	fmt.Println("plain")
	plain()
	fmt.Println("with a defer in the body")
	withDefer()
}
