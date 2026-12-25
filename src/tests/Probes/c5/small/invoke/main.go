package main

import "fmt"

type Handler func(string)

func (h Handler) Invoke(s string) { fmt.Println("method", s) }
func main()                       { h := Handler(func(s string) { fmt.Println("func", s) }); h.Invoke("a"); h("b") }
