package main

import "fmt"

func main() {
	var fs []func() int
	i := 0
top:
	v := i
	fs = append(fs, func() int { return v })
	i++
	if i < 3 {
		goto top
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}
