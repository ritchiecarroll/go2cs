package main

import "fmt"

type Object interface{ Name() string }

type obj struct{ n string }

func (o *obj) Name() string { return o.n }

func mk() (*obj, error) { return &obj{"c"}, nil }

func conc() {
	var o Object
	var err error
	o, err = mk()
	fmt.Println(o.Name(), err)
}

func ret() (Object, error) { return mk() }

func gen[T Object](f func() (T, error)) {
	var o Object
	var err error
	o, err = f()
	fmt.Println(o.Name(), err)
}

func main() { conc(); o, _ := ret(); fmt.Println(o.Name()); gen(mk) }
