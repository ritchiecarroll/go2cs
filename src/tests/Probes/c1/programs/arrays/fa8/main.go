package main

import "fmt"

type A [4]byte

func to[T ~[4]byte](t T) [4]byte   { return [4]byte(t) }
func from[T ~[4]byte](a [4]byte) T { return T(a) }
func imp[T ~[4]byte](t T) [4]byte  { return t }

func main() { fmt.Println(to(A{1}), from[A]([4]byte{2}), imp(A{3})) }
