package main

import "fmt"

type T int

func F[T any]() (res string) {
	defer func() { res = fmt.Sprint(recover()) }()
	_ = interface{ T() T }(nil).(T)
	return
}

func main() {
	fmt.Println(F[T]())
}
