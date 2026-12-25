package main

import "fmt"

func main() {
	defer func() {
		r := recover()
		fmt.Println("recovered:", r)
		err, ok := r.(error)
		fmt.Println(ok, err)
	}()
	var a any = []int{1}
	var b any = []int{1}
	fmt.Println("before")
	fmt.Println(a == b)
	fmt.Println("after")
}
