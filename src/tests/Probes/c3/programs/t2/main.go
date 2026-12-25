package main

import "fmt"

func iface[T any](v T) any {
	type stringer interface{ Str(T) }
	return struct{ S stringer }{}
}

func main() { fmt.Println(iface(1)) }
