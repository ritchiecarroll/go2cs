package main

import "fmt"

var a = make(map[string]interface{ Name() string })
var b = make(chan interface{ Name() string }, 1)
var c = []interface{ Name() string }{nil}

func main() { fmt.Println(len(a), cap(b), len(c)) }
