package main

import "fmt"

type Store interface{ Get() string }

type memory struct{}

func (memory) Get() string { return "value" }

type base struct{ Store }

type service struct{ base }

func main() {
	var v any = service{base{memory{}}}
	s, ok := v.(Store)
	fmt.Println(ok)
	if ok {
		fmt.Println(s.Get())
	}
	switch v.(type) {
	case Store:
		fmt.Println("case Store")
	default:
		fmt.Println("default")
	}
	_, ok = any(&service{base{memory{}}}).(Store)
	fmt.Println("pointer", ok)
	_, ok = any(base{memory{}}).(Store)
	fmt.Println("one level", ok)
}
