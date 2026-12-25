package main

import "fmt"

func three() (int, int, int)     { return 1, 2, 3 }
func first(a, b, c int) (int)    { return a }
func two(a int) (int, int)       { return a, a + 1 }

func main() { var r, n = two(first(three())); fmt.Println(r, n) }
