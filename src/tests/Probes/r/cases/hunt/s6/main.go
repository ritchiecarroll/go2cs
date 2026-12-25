package main

import (
	"fmt"

	"shape/loc"
	"shape/mem"
)

func main() {
	b, _ := loc.New(func() (*mem.Mem, error) { return &mem.Mem{Text: "hello"}, nil }).Create()
	fmt.Println(b.Load(nil), b.Name())
}
