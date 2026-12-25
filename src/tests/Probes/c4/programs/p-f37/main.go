package main

import (
	"fmt"
	"reflect"
)

type quad [4]int

func main() {
	defer func() { fmt.Println(recover()) }()
	q := quad{1, 2, 3, 4}
	s := reflect.ValueOf(&q).Elem().Slice(1, 3)
	fmt.Println(s, s.Len())
	s.Index(0).SetInt(9)
	fmt.Println(q)
}
