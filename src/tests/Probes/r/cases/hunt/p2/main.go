package main

import "fmt"

type Sizer interface{ Size() int }

type Box[S Sizer] struct {
	In S
	s  string
}

func (b *Box[S]) Set(s string) { b.s = s }
func (b *Box[S]) Size() int    { return b.In.Size() + len(b.s) }

type leaf int

func (l leaf) Size() int { return int(l) }

type Setter[T any] interface {
	*T
	Set(string)
	Size() int
}

func Make[T any, PT Setter[T]](s string) (T, int) {
	var v T
	PT(&v).Set(s)
	return v, PT(&v).Size()
}

func InPlace[T any, PT interface {
	*T
	Set(string)
}](p PT) {
	p.Set("in place")
}

func Hand[S Sizer](x S) int {
	b := Box[S]{In: x}
	InPlace[Box[S]](&b)
	return b.Size()
}

func main() {
	v, n := Make[Box[leaf]]("abc")
	fmt.Println(v.s, n)
	fmt.Println(Hand(leaf(2)))
}
