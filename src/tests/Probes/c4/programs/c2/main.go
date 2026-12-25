package main

import (
	"example.com/c2/node/store"
	"fmt"
)

func main() {
	a, b := store.Make()
	fmt.Println(a.Get(), b.Get(), a.N, b.M["a"].N)
}
