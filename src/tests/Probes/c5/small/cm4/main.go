package main

import "fmt"

type inner struct{ Mark int }
type mid struct{ inner }

func (mid) Mark() string { return "m" }

type base struct{ mid }
type over base
type top struct{ over }

type I interface{ Mark() string }
func main() { var i I = top{}; fmt.Println(i.Mark()) }
