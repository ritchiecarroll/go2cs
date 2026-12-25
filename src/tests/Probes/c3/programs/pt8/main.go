package main

import "fmt"

type Getter[K, V any] interface{ Get() V }
type One struct{}

func (One) Get() int { return 1 }

func some[K any]() Getter[K, int] { return One{} }

func main() { fmt.Println(some[string]().Get()) }
