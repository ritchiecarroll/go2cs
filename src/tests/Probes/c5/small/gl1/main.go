package main

import (
	"encoding/json"
	"fmt"
	"sync"
)

type Box[T any] struct {
	sync.Mutex
	V T
}

type Cache[K comparable, V any] struct {
	sync.RWMutex
	Items map[K]V
}

func main() {
	b := &Box[int]{V: 3}
	fmt.Println(b.V)
	fmt.Printf("%v %+v\n", b, b)
	j, err := json.Marshal(b)
	fmt.Println(string(j), err)
	c := &Cache[string, int]{Items: map[string]int{"a": 1}}
	fmt.Printf("%+v\n", c.Items)
	fmt.Println(c)
	j, err = json.Marshal(c)
	fmt.Println(string(j), err)
}
