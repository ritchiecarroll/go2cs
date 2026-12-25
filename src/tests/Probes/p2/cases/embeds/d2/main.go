package main

import (
	"fmt"

	"example.com/probe/c1"
	"example.com/probe/c12"
	"example.com/probe/c13"
	"example.com/probe/c2"
	"example.com/probe/c3"
	"example.com/probe/c7"
)

func main() {
	fmt.Println("c1", c1.Run())
	fmt.Println("c2", c2.Run())
	fmt.Println("c3", c3.Run())
	fmt.Println("c7", c7.Run())
	fmt.Println("c12", c12.Run())
	fmt.Println("c13", c13.Run())
}
