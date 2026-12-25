package main

import "fmt"

func poll[F ~func() (bool, error)](f F) { fmt.Println(f()) }

func main() { poll(func() (bool, error) { return true, nil }) }
