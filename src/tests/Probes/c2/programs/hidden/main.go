package main

import "fmt"

type Store interface{ Get() string }

type memory struct{}

func (memory) Get() string { return "value" }

type base struct{ Store }

type labeled struct {
	base
	Store string
}

func main() {
	var v any = labeled{base{memory{}}, "main"}
	_, ok := v.(Store)
	fmt.Println(ok)
}
