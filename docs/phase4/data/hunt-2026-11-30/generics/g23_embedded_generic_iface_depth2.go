package main

import "fmt"

type Getter[T any] interface{ Get() T }

type Source[T any] interface {
	Getter[T]
	Name() string
}

type Named[T any] interface {
	Source[T]
	Tag() int
}

type val[T any] struct {
	v T
}

func (x val[T]) Get() T        { return x.v }
func (x val[T]) Name() string  { return "val" }
func (x val[T]) Tag() int      { return 7 }

func Show[T any](n Named[T]) string {
	var g Getter[T] = n
	var s Source[T] = n
	return fmt.Sprint(g.Get(), s.Name(), n.Tag())
}

func main() {
	fmt.Println(Show[int](val[int]{3}))
	var n Named[string] = val[string]{"s"}
	fmt.Println(n.Get(), n.Name())
	_, ok := any(n).(Getter[string])
	_, ok2 := any(n).(Getter[int])
	fmt.Println(ok, ok2)
}
