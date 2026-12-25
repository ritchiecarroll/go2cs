package main

import (
	"fmt"

	"example.com/probe/c1"
	"example.com/probe/c12"
	"example.com/probe/c13"
	"example.com/probe/c17"
	"example.com/probe/c18"
	"example.com/probe/c19"
	"example.com/probe/c2"
	"example.com/probe/c3"
	"example.com/probe/c5"
	"example.com/probe/c6"
	"example.com/probe/c7"
)

func main() {
	fmt.Println("c1", c1.Run())
	fmt.Println("c2", c2.Run())
	fmt.Println("c3", c3.Run())
	fmt.Println("c5", c5.Run())
	fmt.Println("c6", c6.Run())
	fmt.Println("c7", c7.Run())
	fmt.Println("c12", c12.Run())
	fmt.Println("c13", c13.Run())
	fmt.Println("c17", c17.Run())
	fmt.Println("c18", c18.Run())
	fmt.Println("c19", c19.Run())
}
