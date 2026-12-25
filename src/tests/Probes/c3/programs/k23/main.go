package main

import "fmt"

type my string

func main() {
	fmt.Println(string(rune(-1)), my(rune(-5)), string(-1) == "\ufffd", my(-1) == "\ufffd")
	const n = -3
	fmt.Println(string(n) == "\ufffd", string(rune(n)) == "\ufffd")
	var x any = string(-1)
	fmt.Println(x)
}
