package main

import (
	"fmt"

	"go/olib"
)

type obj struct{ n string }

func (o *obj) Name() string { return o.n }

type ListFunc[T olib.Object] func(n string) (T, error)

func multi[T olib.Object](f ListFunc[T]) {
	var o olib.Object
	var err error
	o, err = f("multi")
	fmt.Println(o.Name(), err)
}

func main() {
	var mk ListFunc[olib.Object] = func(n string) (olib.Object, error) { return &obj{n}, nil }
	multi(mk)
}
