package main

import "fmt"

// mongo-driver's shape: a named func type with a method, embedded in a struct; the method is promoted.
type ValueDecoderFunc func(n int) error

func (fn ValueDecoderFunc) DecodeValue(n int) error { return fn(n) }

type ValueDecoder interface {
	DecodeValue(n int) error
}

type typeDecoder struct {
	ValueDecoderFunc
	name string
}

func main() {
	d := typeDecoder{ValueDecoderFunc: func(n int) error { return fmt.Errorf("decoded %d", n) }, name: "t"}
	fmt.Println(d.DecodeValue(1))
	var vd ValueDecoder = d
	fmt.Println(vd.DecodeValue(2))
}
