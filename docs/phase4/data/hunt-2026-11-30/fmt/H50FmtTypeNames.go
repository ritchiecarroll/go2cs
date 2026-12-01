package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

type T struct{}
type Fn func(int) string
type Ch chan<- int
type E interface{ M() }

func main() {
	var e E
	vals := []any{T{}, &T{}, []T{}, map[string]*T{}, func() {}, Fn(nil), make(chan int), Ch(nil), make(<-chan string), struct {
		A int
		B string
	}{}, [3]*int{}, e, errors.New("x"), io.EOF, os.Stdout, new(int), new(any), [][]map[int]bool{}, func(int, ...string) (bool, error) { return false, nil }}
	for _, v := range vals {
		fmt.Printf("%T\n", v)
	}
}
