package main

import "fmt"

func not[T ~bool](a T) T { return !a }

func main() { fmt.Println(not(true)) }
