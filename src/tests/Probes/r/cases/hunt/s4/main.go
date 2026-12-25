package main

import (
	"fmt"
	"io"
	"shape/loc"
	"shape/mem"
)

func main() {
	b, _ := loc.New(func() (*mem.Mem, error) { return &mem.Mem{Text: "hello"}, nil }).Create()
	r, _ := b.Open()()
	x, _ := io.ReadAll(r)
	fmt.Println(string(x))
}
