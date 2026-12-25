package main

import "fmt"

func f() (r [2]int)          { p := &r; defer func() { p[1] = 9 }(); r[0] = 1; return }
func g(a *[2]int) (r [2]int) { r = *a; return }
func main()                  { fmt.Println(f()); a := [2]int{1, 2}; r := g(&a); a[0] = 7; fmt.Println(r) }
