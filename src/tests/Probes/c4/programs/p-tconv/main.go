package main

import "fmt"

type pt struct{ X, Y int }
type other struct{ X, Y int }

func to[T ~struct{ X, Y int }](v T) other { return other(v) }
func from[T ~struct{ X, Y int }](v other) T { return T(v) }
func sum[T ~struct{ X, Y int }](v T) int { u := struct{ X, Y int }(v); return u.X + u.Y }

func main() { fmt.Println(to(pt{1, 2}), from[pt](other{3, 4}), sum(pt{5, 6})) }
