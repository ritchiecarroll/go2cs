package main

import "fmt"

type hook func()

func run(f hook) {
	defer f()
	panic("boom")
}

func main() {
	run(func() { fmt.Println("recovered", recover()) })
	fmt.Println("after")
}
