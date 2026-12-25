package main

import "fmt"

type Setter[T any] interface{ *T; Set(string) }
type SetGetter[T any] interface{ Setter[T]; Get() string }
type Item struct{ s string }

func (i *Item) Set(s string) { i.s = s }
func (i *Item) Get() string  { return i.s }
func set[T any, PT Setter[T]](p PT) { p.Set("x") }
func run[T any, PT SetGetter[T]]() { var t T; set[T, PT](&t); fmt.Println(PT(&t).Get()) }

func main() { run[Item]() }
