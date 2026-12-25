package main

import "fmt"

type Pair [2]int

func (p Pair) Key() string { return fmt.Sprint(p[0]) }
func inner[K comparable, T interface{ ~[2]int; Key() K }](v T) K { return v.Key() }
func outer[K comparable, T interface{ ~[2]int; Key() K }](v T) K { return inner[K](v) }

func main() { fmt.Println(outer[string](Pair{1, 2})) }
