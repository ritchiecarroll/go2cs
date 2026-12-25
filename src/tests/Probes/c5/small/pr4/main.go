package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
)

type batch struct {
	N  int
	wg sync.WaitGroup
}

type str struct {
	N  int
	mu sync.Mutex
}

func (s *str) String() string { return fmt.Sprint("str ", s.N) }

func use() *batch { b := &batch{N: 1}; b.wg.Add(1); b.wg.Done(); return b }

func main() {
	x, y := use(), use()
	fmt.Println("struct ==", *x == *y, "fresh", *x == batch{N: 1})
	y.wg.Add(2)
	fmt.Println("struct DeepEqual", reflect.DeepEqual(x, y))
	fmt.Println(&str{N: 4})
	j, _ := json.Marshal(y)
	fmt.Println(string(j))
	fmt.Printf("%+v\n", x)
}
