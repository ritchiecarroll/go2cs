package main

import "fmt"

type inner struct{ Mark int }
type mid struct{ inner }

func (mid) Mark() string { return "m" }

type base struct{ mid }
type over base
type top struct{ over }

func main() { var t top; t.inner.Mark = 3; fmt.Println(t.over.inner.Mark, t.mid.Mark()) }
