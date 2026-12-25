package main

import (
	"fmt"

	"example.com/p6/store"
)

func main() {
	s, puts := store.New()
	fmt.Println(s.Put("a", "1"), s.Get("a"), s.Name(), puts())
	n, ok := s.(interface{ Name() string })
	fmt.Println(n.Name(), ok)
	fmt.Println(store.All()...)
}
