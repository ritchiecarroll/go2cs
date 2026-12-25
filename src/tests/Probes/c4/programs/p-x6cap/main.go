package main

import "fmt"

func main() { var x []int64; x = append(x, 1); fmt.Println(cap(x)); var b []byte; b = append(b, 1); fmt.Println(cap(b)) }
