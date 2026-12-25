package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type base struct{ inner }

func main() { type local base; var l local; f := l.Set; f(3); fmt.Println(l.v) }
