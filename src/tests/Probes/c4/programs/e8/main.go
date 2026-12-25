package main

import (
	"example.com/e8/registry"
	"fmt"
)

func main() { fmt.Println(registry.Make().Get(), registry.MakeN().Get()) }
