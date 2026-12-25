package main

import (
	"errors"
	"fmt"
)

type T struct{}

func (t *T) Name() string {
	if t == nil {
		return "nil T"
	}
	return "T"
}

type MyErr struct{}

func (e *MyErr) Error() string { return "myerr" }

func get(fail bool) error {
	var p *MyErr
	if fail {
		p = &MyErr{}
	}
	return p
}

func main() {
	var p *T
	var i interface{ Name() string } = p
	fmt.Println(i != nil, i.Name())
	fmt.Printf("%v %T\n", i, i)
	e := get(false)
	fmt.Println(e == nil, e != nil)
	fmt.Printf("%T\n", e)
	var target *MyErr
	fmt.Println(errors.As(get(true), &target), target != nil)
	var x any
	fmt.Printf("%v %T %#v\n", x, x, x)
}
