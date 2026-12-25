package main

import "fmt"

type F func() (int, error)

func retry[F2 any](f func() (F2, error)) F2 { v, _ := f(); return v }

func main() { fmt.Println(retry(F(func() (int, error) { return 1, nil }))) }
