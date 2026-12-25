package main

import (
	"fmt"
	"reflect"
)

type feed chan int

func main() {
	c := make(feed, 1)
	c <- 5
	i, v, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)}, {Dir: reflect.SelectDefault}})
	fmt.Println(i, v, ok)
}
