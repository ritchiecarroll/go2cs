package main

import "fmt"

type Setter[T any] interface{ *T; Set(string) }
type Labeled[T, U any] interface{ *T; Set(U); Label() string }
type Item struct{ s string }

func (i *Item) Set(s string)  { i.s = s }
func (i *Item) Label() string { return i.s }
func set[T any, PT Setter[T]](p PT) { p.Set("x") }
func run[T any, PT Labeled[T, string]]() { var t T; set[T, PT](&t); fmt.Println(PT(&t).Label()) }

func main() { run[Item]() }
