package main

import "fmt"

func g() (int, int)            { return 1, 2 }
func f(a, b int) (int, string) { return a + b, "s" }
func main()                    { var a, b = f(g()); fmt.Println(a, b) }
