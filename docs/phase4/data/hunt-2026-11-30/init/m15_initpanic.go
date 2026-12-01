package main

import "fmt"

func init() { panic("boom in init") }

func main() { fmt.Println("main") }
