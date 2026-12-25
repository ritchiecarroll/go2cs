package main

import (
	"fmt"
	"reflect"
)

type G[T any] struct{ V T }

func f[T any](v T) string { return reflect.TypeOf(v).String() }

func main() {
	type loc struct{ A int }
	fmt.Println(f(loc{1}), f(G[loc]{}))
}
