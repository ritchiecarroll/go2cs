package main

import (
	"fmt"
	"reflect"
	"sync"
	"time"
)

// A goroutine started from a reflect.MakeFunc function can block, and start goroutines of its own.
func main() {
	c := make(chan int)

	send := reflect.MakeFunc(reflect.TypeFor[func()](), func([]reflect.Value) []reflect.Value {
		c <- 1
		return nil
	}).Interface().(func())

	go send()
	time.Sleep(10 * time.Millisecond)
	fmt.Println(<-c)

	add := reflect.MakeFunc(reflect.TypeFor[func(int, int)](), func(args []reflect.Value) []reflect.Value {
		go func() {
			time.Sleep(10 * time.Millisecond)
			c <- int(args[0].Int() + args[1].Int())
		}()
		return nil
	}).Interface().(func(int, int))

	go add(2, 3)
	fmt.Println(<-c)

	var wait sync.WaitGroup
	wait.Add(1)
	go func() {
		defer wait.Done()
		defer send()
		time.Sleep(10 * time.Millisecond)
	}()
	fmt.Println(<-c)
	wait.Wait()
}
