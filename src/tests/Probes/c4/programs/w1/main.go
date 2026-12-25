package main

import (
	"fmt"
	"os"
)

var socks = make(map[string]interface {
	File() (*os.File, error)
})

type f struct{}

func (f) File() (*os.File, error) { return os.Stdout, nil }

func main() {
	socks["a"] = f{}
	fmt.Println(len(socks))
}
