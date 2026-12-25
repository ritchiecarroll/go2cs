package main

import (
	"fmt"
	"reflect"
)

type ticks = chan int

func main() {
	c := make(ticks, 1)
	c <- 5
	i, v, ok := reflect.Select([]reflect.SelectCase{
		{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)},
		{Dir: reflect.SelectDefault},
	})
	fmt.Println(i, v, ok)
}
