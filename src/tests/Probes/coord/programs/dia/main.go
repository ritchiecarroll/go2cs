package main

import "fmt"

type R interface{ Read() int }
type RC interface {
	R
	Close() int
}
type RS interface {
	Read() int
	Seek() int
}
type All interface {
	RC
	RS
}

type file struct{ n int }

func (f file) Read() int  { return f.n }
func (f file) Close() int { return f.n * 2 }
func (f file) Seek() int  { return f.n * 3 }

func sum[T All](v T) int { return v.Read() + v.Close() + v.Seek() }

type box[T All] struct{ v T }

func (b box[T]) read() int { return b.v.Read() }

func mk[T All](v T) *box[T] { return &box[T]{v} }

func main() {
	fmt.Println(sum(file{1}), mk(file{2}).read())
	var a any = mk(file{3})
	_, ok := a.(*box[file])
	fmt.Println(ok)
}
