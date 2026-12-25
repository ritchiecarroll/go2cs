package main

import (
	"errors"
	"fmt"
)

type Object interface{ Name() string }

type obj struct{ n string }

func (o *obj) Name() string { return o.n }

type ListFunc[T Object] func(n string) (T, error)

func single[T Object](t T) {
	var o Object = t
	fmt.Println("single", o.Name())
}

func multi[T Object](f ListFunc[T]) {
	var o Object
	var err error
	o, err = f("m")
	fmt.Println("multi", o.Name(), err)
	t, _ := f("t")
	var o2 Object = t
	fmt.Println("single in multi", o2.Name())
}

func closure[T Object](f ListFunc[T]) {
	var o Object
	g := func() error {
		var err error
		o, err = f("c")
		return err
	}
	fmt.Println("closure", g(), o.Name())
}

func viaAny[T Object](f ListFunc[T]) {
	var a any
	var err error
	a, err = f("a")
	fmt.Println("any", a.(Object).Name(), err)
}

func ret[T Object](f ListFunc[T]) (Object, error) { return f("r") }

func main() {
	var mk ListFunc[*obj] = func(n string) (*obj, error) { return &obj{n}, nil }
	single[*obj](&obj{"s"})
	multi[*obj](mk)
	closure[*obj](mk)
	viaAny[*obj](mk)
	o, err := ret[*obj](mk)
	fmt.Println("ret", o.Name(), err, errors.Is(err, nil))
}
