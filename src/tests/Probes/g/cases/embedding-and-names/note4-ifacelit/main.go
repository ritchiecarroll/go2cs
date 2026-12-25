package main

import "fmt"

type v struct{}

func (v) String() string { return "v" }

func main() {
	fmt.Println(interface{ String() string }(v{}).String())
}
