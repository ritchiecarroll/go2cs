package main

import "fmt"
import "os"

func main() {
	_ = os.Args
	var p *int
	var m map[string]int
	var s []int
	var f func()
	println(p, m, s, f == nil)
	fmt.Println("x")
}
