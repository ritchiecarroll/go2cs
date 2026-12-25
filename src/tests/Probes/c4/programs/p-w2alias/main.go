package main

import "fmt"

type Cell[T any] = struct{ Row, Col T }

func main() { var c Cell[int]; c.Row = 1; fmt.Println(c) }
