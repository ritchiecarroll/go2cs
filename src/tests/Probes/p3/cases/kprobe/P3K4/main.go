package main

// The Known issues workaround for a channel type parameter converted to a directional channel.

import (
	"fmt"
	"reflect"
)

type C chan int

func viaAny[X ~chan int](c X) any { return (<-chan int)(any(c).(chan int)) }

func sendVia[X ~chan int](c X) any { return (chan<- int)(any(c).(chan int)) }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name+":", f())
}

func main() {
	ch := make(chan int, 1)
	try("workaround", func() any { return reflect.TypeOf(viaAny(ch)) })
	try("workaround send", func() any { return reflect.TypeOf(sendVia(ch)) })
	try("workaround same channel", func() any {
		r := viaAny(ch).(<-chan int)
		ch <- 4
		return <-r
	})
	try("workaround defined", func() any { return reflect.TypeOf(viaAny(C(ch))) })
}
