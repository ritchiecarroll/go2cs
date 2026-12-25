package main

import "fmt"

type Wrapper func(int) int

func conv[F ~func(int) int](f F) Wrapper { return Wrapper(f) }

func main() { fmt.Println(conv(func(i int) int { return i + 1 })(2)) }
