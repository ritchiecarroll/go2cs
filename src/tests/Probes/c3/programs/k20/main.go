package main

import (
	"fmt"
	"reflect"
	"time"
)

func main() {
	c := make(chan int)
	var f func()
	f = reflect.MakeFunc(reflect.TypeOf(f), func([]reflect.Value) []reflect.Value {
		c <- 1
		return nil
	}).Interface().(func())
	go f()
	time.Sleep(20 * time.Millisecond)
	fmt.Println(<-c)
}
