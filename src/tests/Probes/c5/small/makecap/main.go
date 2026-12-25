package main

import "fmt"

func mk(c int) (n int) { defer func() { fmt.Println(recover()) }(); return cap(make([]int, 5, c)) }
func main()            { fmt.Println(mk(3)); fmt.Println(mk(8)); fmt.Println(mk(0)) }
