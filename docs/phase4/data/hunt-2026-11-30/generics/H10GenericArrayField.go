package main

import "fmt"

type Ring[T any] struct {
	buf [4]T
	n   int
}

func (r Ring[T]) With(v T) Ring[T] { r.buf[r.n%4] = v; r.n++; return r }
func (r *Ring[T]) Put(v T)         { r.buf[r.n%4] = v; r.n++ }
func (r Ring[T]) Last() T          { return r.buf[(r.n+3)%4] }

func main() {
	var r Ring[string]
	r2 := r.With("a")
	fmt.Println(r.n, r2.n, r.buf, r2.buf)
	for _, s := range []string{"b", "c", "d", "e", "f"} {
		r.Put(s)
	}
	fmt.Println(r.n, r.buf, r.Last())
	copyR := r
	copyR.Put("z")
	fmt.Println(r.buf, copyR.buf)
	rs := []Ring[int]{{}, {}}
	rs[1].Put(5)
	fmt.Println(rs)
}
