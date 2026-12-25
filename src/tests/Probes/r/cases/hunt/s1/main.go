package main

import (
	"fmt"
	"io"

	"shape/loc"
	"shape/mem"
)

func main() {
	b, _ := loc.New(func() (*mem.Mem, error) { return &mem.Mem{Text: "hello"}, nil }).Create()
	err := b.Load(func(rd io.Reader) error {
		x, err := io.ReadAll(rd)
		fmt.Println(string(x))
		return err
	})
	fmt.Println(b.Name(), err)
}
