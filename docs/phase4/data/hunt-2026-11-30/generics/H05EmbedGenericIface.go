package main

import "fmt"

type Getter[T any] interface{ Get() T }

type Reader[T any] interface{ Read() T }
type RW[T any] interface {
	Reader[T]
	Write(T)
}

type cell[T any] struct{ v T }

func (c *cell[T]) Get() T   { return c.v }
func (c *cell[T]) Read() T  { return c.v }
func (c *cell[T]) Write(v T) { c.v = v }

type Wrapper[T any] struct {
	Getter[T]
	tag string
}

func Use[T any](rw RW[T], v T) T {
	rw.Write(v)
	var r Reader[T] = rw
	return r.Read()
}

func main() {
	c := &cell[int]{4}
	w := Wrapper[int]{c, "w"}
	fmt.Println(w.Get(), w.tag)
	fmt.Println(Use[string](&cell[string]{}, "hi"))
	var g Getter[int] = w
	c.v = 9
	fmt.Println(g.Get())
	_, ok := any(w).(Reader[int])
	fmt.Println(ok)
}
