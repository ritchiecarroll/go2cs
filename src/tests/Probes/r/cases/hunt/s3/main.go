package main

import (
	"fmt"
	"shape/loc"
	"shape/mem"
	"strings"
)

func main() {
	b, _ := loc.New(func() (*mem.Mem, error) { return &mem.Mem{Text: "hello"}, nil }).Create()
	fmt.Println(b.Hooks()[0](strings.NewReader("q")))
}
