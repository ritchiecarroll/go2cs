package main

import (
	"fmt"
	"reflect"
)

// The slots beside the first ones: an inner literal whose type is elided under a pointer element,
// a source of a defined directional type, a nil source, a defined container and every variadic
// argument after the first.

type RC <-chan int

type (
	recvSlice []<-chan int
	recvMap   map[string]<-chan int
	recvArray [1]<-chan int
	recvChan  chan (<-chan int)
)

func dir(c <-chan int) string { return reflect.TypeOf(c).String() }

func variadic(cs ...<-chan int) {
	for i, c := range cs {
		fmt.Println("variadic", i, reflect.TypeOf(c))
	}
}

func followups() {
	ch := make(chan int, 1)
	rc := RC(ch)
	var none chan int

	fmt.Println("pointer slice:", dir([]*h{{R: ch}}[0].R), dir([]*h{{ch}}[0].R))
	fmt.Println("pointer map:", dir(map[string]*h{"a": {ch}}["a"].R))
	fmt.Println("nested:", dir([][]<-chan int{{ch}}[0][0]), dir(map[string]h{"a": {R: ch}}["a"].R))

	fmt.Println("defined source:", dir([]<-chan int{rc}[0]), dir(h{R: rc}.R), dir(map[string]<-chan int{"a": rc}["a"]))
	sent := make(chan (<-chan int), 1)
	sent <- rc
	fmt.Println("defined sent:", dir(<-sent))

	fmt.Println("nil source:", dir([]<-chan int{none}[0]), dir(h{R: none}.R), []<-chan int{none}[0] == nil)

	fmt.Println("defined container:", dir(recvSlice{ch}[0]), dir(recvMap{"a": ch}["a"]), dir(recvArray{ch}[0]))
	rcc := make(recvChan, 1)
	rcc <- ch
	fmt.Println("defined channel:", dir(<-rcc))

	variadic(ch, ch, rc, none)
	for i, c := range append([]<-chan int{}, ch, ch, rc, none) {
		fmt.Println("append", i, reflect.TypeOf(c))
	}
}
