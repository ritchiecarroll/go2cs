package main

import "fmt"

var table = mk()

func mk() []int { panic("boom in initializer") }

func main() { fmt.Println("main", len(table)) }
