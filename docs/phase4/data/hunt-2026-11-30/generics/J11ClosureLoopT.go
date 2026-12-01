package main

import "fmt"

func Thunks[T any](xs []T) []func() T {
	var fs []func() T
	for _, x := range xs {
		fs = append(fs, func() T { return x })
	}
	for i := 0; i < len(xs); i++ {
		fs = append(fs, func() T { return xs[i] })
	}
	return fs
}

func main() {
	for _, f := range Thunks([]string{"a", "b"}) {
		fmt.Print(f(), " ")
	}
	fmt.Println()
}
