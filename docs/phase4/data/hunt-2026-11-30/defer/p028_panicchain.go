package main

import (
	"fmt"
	"os"
)

func inner() {
	defer func() {
		panic("second")
	}()
	panic("first")
}

func main() {
	defer fmt.Println("main deferred runs")
	func() {
		defer func() {
			r := recover()
			fmt.Println("recovered:", r)
		}()
		inner()
	}()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("late", r)
			os.Exit(3)
		}
	}()
	var p *struct{ x int }
	fmt.Println(p.x)
}
