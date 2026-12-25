package main

import "fmt"

type A [4]byte

func arr[T ~[4]byte](t T) (r [4]byte) {
	for i, x := range t {
		r[i] = x
	}
	return r
}

func back[T ~[4]byte](r [4]byte) (t T) {
	for i := range r {
		t[i] = r[i]
	}
	return t
}

func main() { fmt.Println(arr(A{1, 2}), back[A]([4]byte{3}), arr([4]byte{4})) }
