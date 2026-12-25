package main

import "fmt"

type Object interface{ Name() string }

type obj struct{ n string }

func (o *obj) Name() string { return o.n }

type ListFunc[T Object] func(n string) (T, error)

func use[T Object](f ListFunc[T]) { t, _ := f("x"); fmt.Println(t.Name()) }

func mkf(n string) (*obj, error) { return &obj{n}, nil }

func main() {
	var mk ListFunc[*obj] = mkf
	use(mk)
	use[*obj](mkf)
	use(ListFunc[*obj](mkf))
	use[*obj](func(n string) (*obj, error) { return &obj{n}, nil })
}
