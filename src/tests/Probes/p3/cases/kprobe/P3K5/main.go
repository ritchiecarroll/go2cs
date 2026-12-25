package main

// The two conversions the Known issues entry says do not build.

import (
	"fmt"
	"reflect"
)

func recvOf[X ~chan int](c X) any { return (<-chan int)(c) }

func bothOf[X ~chan int](c X) any { return (chan int)(c) }

func main() {
	ch := make(chan int, 1)
	fmt.Println(reflect.TypeOf(recvOf(ch)), reflect.TypeOf(bothOf(ch)))
}
