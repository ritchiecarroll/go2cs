package main

import "fmt"
import "reflect"

func main() {
	ch := make(chan int)
	f := reflect.MakeFunc(reflect.TypeOf(func() {}), func([]reflect.Value) []reflect.Value { go func() { ch <- 1 }(); fmt.Println(<-ch); return nil })
	f.Interface().(func())()
}
