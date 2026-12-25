package main

import "fmt"

type S1[T any] struct {
	A [2]T
	N int
	X T
}

type One[T any] struct {
	N int
	X T
}

type Sl[T any] struct {
	N int
	L []T
}

func f1[T any](v T) (r S1[T]) {
	defer func() { r.N++ }()
	return S1[T]{A: [2]T{v, v}, X: v}
}

func f2[T any](v T) S1[T] {
	var r S1[T]
	r.X = v
	r.A[0] = v
	r.A[1] = v
	return r
}

func f3[T any](v T) (r One[T]) {
	defer func() { r.N++ }()
	return One[T]{X: v}
}

func f4[T any](v T) (r One[T], err error) {
	r = One[T]{X: v}
	return
}

func f5[T any](v T) (r Sl[T]) {
	defer func() { r.N++ }()
	r.L = append(r.L, v)
	return
}

func f6[T any](v T) (r T, ok bool) {
	defer func() { ok = true }()
	r = v
	return
}

func f7[T any](v T) (r [2]T) {
	defer func() { recover() }()
	r = [2]T{v, v}
	return
}

func F8[T any](v T) (r One[T], err error) {
	if v2 := any(v); v2 == nil {
		return r, fmt.Errorf("nil")
	}
	r.X = v
	return r, nil
}

func (o One[T]) M(v T) (r One[T]) {
	defer func() { r.N += o.N }()
	return One[T]{1, v}
}

func (o One[T]) V(v T) (r T) {
	defer func() { recover() }()
	return v
}

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	f()
}

func main() {
	v := [2]int{3, 4}
	try("f1", func() { r := f1(v); fmt.Println("f1", r.N, r.X[1], r.A[1][1]) })
	try("f3", func() { r := f3(v); fmt.Println("f3", r.N, r.X[1]) })
	try("F8", func() { r, _ := F8(v); fmt.Println("F8", r.N, r.X[1]) })
	try("M", func() { r := One[[2]int]{2, v}.M(v); fmt.Println("M", r.N, r.X[1]) })
	try("V", func() { r := One[[2]int]{2, v}.V(v); fmt.Println("V", r[1]) })
}
