package main

import "fmt"

type flag bool

func isTrue[T ~bool](v T) bool { return v == true }

func main() { fmt.Println(isTrue(flag(true)), isTrue(true), isTrue(false)) }
