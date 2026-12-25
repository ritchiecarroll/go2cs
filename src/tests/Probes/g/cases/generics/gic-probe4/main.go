package main

import "fmt"

var sink any

func init() {
	fmt.Println("from-init")
	sink = "init-any"
}

func show(v any) { fmt.Println(v) }

func main() {
	fmt.Println("")
	fmt.Println("ab")
	show("")
	show("xy")
	var a any = ""
	var b any = "ab"
	fmt.Println(a, b, sink)
}
