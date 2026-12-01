package main

import "fmt"

type Box[T any] struct{ V T }

func (b Box[T]) Get() T    { return b.V }
func (b *Box[T]) PGet() T  { return b.V }

func main() {
	b := Box[int]{1}
	f := b.Get
	g := b.PGet
	b.V = 2
	fmt.Println(f(), g(), b.Get())
	bs := []Box[string]{{"a"}, {"b"}}
	var fs []func() string
	for _, x := range bs {
		fs = append(fs, x.Get)
	}
	bs[0].V = "z"
	fmt.Println(fs[0](), fs[1]())
}
