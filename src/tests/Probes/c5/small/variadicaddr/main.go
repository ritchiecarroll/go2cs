package main

import "fmt"

type opt func(*[]int)

func f(xs ...int) { p := &xs; *p = append(*p, 7); (*p)[0] = 9; fmt.Println(xs) }
func main()       { f(1, 2) }
