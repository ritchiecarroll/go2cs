package main

import "fmt"

type F float64

func (f F) Near(o F) bool { return f-o < 0.5 && o-f < 0.5 }

type I int

func (i I) Near(o I) bool { return i == o }

type S []int

func (s S) Near(o S) bool { return len(s) == len(o) }

type B []byte

func (b B) Near(o B) bool { return len(b) == len(o) }

type W string

func (w W) Near(o W) bool { return len(w) == len(o) }

type num[T any] interface {
	~int | ~float64
	Near(T) bool
}

type seq[T any] interface {
	~[]int
	Near(T) bool
}

type text[T any] interface {
	~string | ~[]byte
	Near(T) bool
}

func mid[T num[T]](a, b T) T {
	if a.Near(b) || a > b {
		return a
	}
	return (a + b) / 2
}

func grow[T seq[T]](a, b T) (T, bool) {
	a = append(a, b...)
	return a, a.Near(b)
}

func size[T text[T]](a, b T) (int, bool) { return len(a) + len(b), a.Near(b) }

func plainMid[T ~int | ~float64](a, b T) T { return (a + b) / 2 }

func main() {
	fmt.Println(mid(F(1), F(4)), mid(I(2), I(8)), mid(I(9), I(1)))
	fmt.Println(grow(S{1}, S{2, 3}))
	fmt.Println(size(W("ab"), W("cd")))
	fmt.Println(size(B("abc"), B("d")))
	fmt.Println(plainMid(F(1), F(2)))
}
