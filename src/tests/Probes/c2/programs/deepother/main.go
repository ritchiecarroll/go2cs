package main

import "fmt"

type Store interface {
	Get() string
	Close() string
}

type Getter interface{ Get() string }

type memory struct{}

func (memory) Get() string   { return "value" }
func (memory) Close() string { return "closed" }

type base struct{ Store }

type service struct{ base }

func main() {
	var v any = service{base{memory{}}}
	_, ok := v.(Getter)
	fmt.Println("other interface", ok)
	v = &service{base{memory{}}}
	_, ok = v.(Getter)
	fmt.Println("other, pointer", ok)
}
