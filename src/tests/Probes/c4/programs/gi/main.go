package main

import "fmt"

type Ptr uintptr

func main() { fmt.Println(Ptr(1<<40+1)) }
