package main

import (
	"fmt"
	"reflect"
)

type feed chan [2]int
type ifeed chan int
type g[T any] chan [2]T

func main() {
	i := make(ifeed)
	close(i)
	c, x, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(i)}})
	fmt.Println(c, x.Interface(), ok)
}
