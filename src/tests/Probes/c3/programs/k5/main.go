package main

import "fmt"

var first = func() int { a = false; return 0 }()
var a = true
var b = a

var _ = set("x")
var name = "init"
var copyOf = name

func set(s string) int { name = s; count++; return 0 }

var count = 10
var total = count
var last = total + count

func main() { fmt.Println(first, a, b, name, copyOf, count, total, last) }
