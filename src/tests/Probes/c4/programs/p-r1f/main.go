package main

import "fmt"

func main() {
	defer func() { fmt.Println(recover()) }()
	i := 1
	var s string = "abcdef"[i:][9:]
	fmt.Println(s)
}
