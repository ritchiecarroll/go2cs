package main

import "fmt"

var a = true
var _ = change()
var b = a
var c = func() bool { return b }()

func change() int { a = false; return 0 }

var x = y
var y = f()

func f() int { z++; return z }

var z = 10

func main() { fmt.Println(a, b, c, x, y, z) }
