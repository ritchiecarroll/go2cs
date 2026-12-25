package main

import (
	"fmt"

	"example.com/cli/lib"
)

func main() {
	_, ok := lib.Load().([]struct{ N int })
	fmt.Println(ok)
	switch lib.Load().(type) {
	case []struct{ N int }:
		fmt.Println("yes")
	default:
		fmt.Println("no")
	}
	v, ok := lib.One().(struct{ N int })
	fmt.Println(v, ok)
}
