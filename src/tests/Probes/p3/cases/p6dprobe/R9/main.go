package main

import "fmt"

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

func (b box[T]) via() T { return interface{ Get() T }(b).Get() }

func main() { fmt.Println(box[int]{4}.via()) }
