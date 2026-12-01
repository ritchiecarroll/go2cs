package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

type code int

func (c code) String() string { return "code-" + strconv.Itoa(int(c)) }

type pt struct{ X, Y int }

func try(name string, v any) {
	defer func() {
		r := recover()
		fmt.Printf("%s: %v %T\n", name, r, r)
	}()
	panic(v)
}

func main() {
	try("int", 3)
	try("stringer", code(4))
	try("struct", pt{1, 2})
	try("error", fmt.Errorf("wrapped: %w", os.ErrNotExist))
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer fmt.Println("goroutine defer runs")
		panic(pt{5, 6})
	}()
	wg.Wait()
}
