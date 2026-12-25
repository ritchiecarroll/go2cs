package main

import (
	"fmt"
	"reflect"
)

type named struct {
	reflect.Type
	name string
}

func (n *named) Name() string { return n.name }

type outer struct{ named }
type ptr struct{ *named }

func main() {
	n := &named{reflect.TypeOf(1), "x"}
	var t reflect.Type = n
	fmt.Println(t.Name(), t.Kind(), t.Size())
	t = &outer{*n}
	fmt.Println(t.Name(), t.Kind())
	t = ptr{n}
	fmt.Println(t.Name(), t.Kind())
}
