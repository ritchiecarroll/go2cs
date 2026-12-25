package main

import (
	"fmt"
)

var x, y = 1, 0

func bump() int      { fmt.Println("bump"); return 1 }
func pkg()           { defer func() { fmt.Println(recover()) }(); fmt.Println(x/y, bump()) }
func local(a, b int) { defer func() { fmt.Println(recover()) }(); fmt.Println(a/b, bump()) }
func captured(a, b int) {
	defer func() { fmt.Println(recover(), a, b) }()
	func() { b = 0 }()
	fmt.Println(a/b, bump())
}
func main() { pkg(); local(1, 0); captured(1, 2) }
