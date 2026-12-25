package main

import "fmt"

func main() {
	var fs []func() string
	for x, i := "a", 0; i < 3; i++ {
		fs = append(fs, func() string { return x })
		x += "b"
	}
	fmt.Println(fs[0]())
}
