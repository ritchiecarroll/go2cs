package main

import (
	"fmt"

	"example.com/probe/c1"
	"example.com/probe/c2"
	"example.com/probe/c3"
	"example.com/probe/c4"
	"example.com/probe/c5"
)

func main() {
	fmt.Println("c1", c1.Run())
	fmt.Println("c2", c2.Run())
	fmt.Println("c3", c3.Run())
	fmt.Println("c4", c4.Run())
	fmt.Println("c5", c5.Run())
}
