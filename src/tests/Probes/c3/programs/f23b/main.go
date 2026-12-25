package main

import (
	"fmt"
	"reflect"
)

type hash [4]byte

func main() {
	var a hash
	copy(reflect.ValueOf(&a).Elem().Bytes(), "abcd")
	b := hash{}
	copy(reflect.ValueOf(&b).Elem().Bytes(), "abcd")
	c := hash{1}
	copy(reflect.ValueOf(&c).Elem().Bytes(), "abcd")
	fmt.Println(a, b, c)
}
