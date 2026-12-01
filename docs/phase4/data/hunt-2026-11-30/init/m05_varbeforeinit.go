package main

import "fmt"

var M = mk("M", 1)

func mk(n string, v int) int { fmt.Println("init var", n); return v }

func init() { fmt.Println("init") }

func main() {
	fmt.Println("main start")
	fmt.Println(M)
}
