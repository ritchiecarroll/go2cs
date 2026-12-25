package main

import "fmt"

type Exception struct{ Msg string }

func safe() {
	defer func() { fmt.Println(recover()) }()
	panic("x")
}

func main() {
	safe()
	fmt.Println(Exception{"m"})
}
