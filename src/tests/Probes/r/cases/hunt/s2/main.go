package main

import (
	"fmt"
	"io"
	"shape/loc"
	"shape/mem"
)

func main() {
	b, _ := loc.New(func() (*mem.Mem, error) { return &mem.Mem{Text: "hello"}, nil }).Create()
	x, _ := io.ReadAll(b.All()["a"])
	fmt.Println(string(x))
}
