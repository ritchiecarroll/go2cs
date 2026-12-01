package main

import (
	"fmt"

	"p019_pkginit/sub"
)

var M = mk("main.M", 1)

func mk(n string, v int) int { fmt.Println("init var", n); return v }

func init() { fmt.Println("init main") }

func main() {
	fmt.Println("main start")
	fmt.Println(M, sub.Get())
}
