package main

import "fmt"

var m map[string]int

func set() int { m["a"] = 1; return 1 }

var v = set()

func main() { fmt.Println(v) }
