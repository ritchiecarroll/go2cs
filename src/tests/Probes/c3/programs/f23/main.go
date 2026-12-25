package main

import (
	"fmt"
	"reflect"
)

type hash [4]byte

func main() {
	defer func() { fmt.Println("recovered", recover()) }()
	h := hash{1, 2, 3, 4}
	s := reflect.ValueOf(&h).Elem().Slice(1, 3)
	s.Index(0).SetUint(7)
	fmt.Println(h, s)
}
