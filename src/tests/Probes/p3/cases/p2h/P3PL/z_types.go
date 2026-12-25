package main

import "fmt"

type ib int

func (i ib) String() string { return fmt.Sprint("ib", int(i)) }
func (i ib) Get() int       { return int(i) }

type lbox[T any] interface {
	String() string
	Get() T
}

type pbig interface {
	String() string
	Get() int
}

type es1 string

func (e es1) Error() string  { return "err:" + string(e) }
func (e es1) String() string { return "str:" + string(e) }

type errStr interface {
	error
	String() string
}
