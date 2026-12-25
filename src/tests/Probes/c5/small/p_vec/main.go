package main

import "fmt"
import "unsafe"

type Vec struct{ X, Y int }
type P struct{ A, B int }

func main() { p := P{1, 2}; v := (*Vec)(unsafe.Pointer(&p.A)); v.Y = 9; fmt.Println(p, *v) }
