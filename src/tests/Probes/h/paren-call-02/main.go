package main

import (
	"errors"
	"fmt"
)

var errBoom = errors.New("boom")

func viaErr() (r any) {
	defer func() { r = (recover)() }()
	err := errBoom
	(panic)(err)
}

func viaDefer() (r any) {
	defer func() { r = recover() }()
	defer (panic)(errBoom)
	return nil
}

func viaClosure() (r any) {
	defer func() { r = (recover)() }()
	f := func() int {
		(panic)("lit")
	}
	return f()
}

func lenOf(s []int) int { return (len)(s) }

func viaSwitch(x int) (r any) {
	defer func() { r = recover() }()
	switch x {
	case 1:
		(panic)(fmt.Sprint("sw", x))
	}
	return nil
}

func gen[T any](v T) T { return v }

func two[K comparable, V any](k K, v V) map[K]V { return map[K]V{k: v} }

func main() {
	fmt.Println(viaErr())
	fmt.Println(viaDefer())
	fmt.Println(viaClosure())
	fmt.Println(lenOf([]int{1, 2}))
	fmt.Println(viaSwitch(1))
	ch := make(chan int, 1)
	defer (close)(ch)
	done := make(chan bool)
	go (func() { done <- true })()
	<-done
	fmt.Println((gen[int])(9), (two[string, int])("k", 1))
	defer (println)("deferred")
}
