package main

import "fmt"

type Store interface{ Get() string }

type memory struct{}

func (memory) Get() string { return "value" }

type base struct{ Store }

type service struct{ base }

func main() {
	var s Store = service{base{memory{}}}
	var v any = s
	_, ok := v.(Store)
	fmt.Println(ok)
	fmt.Println(service{base{memory{}}}.Get())
}
