package main

import "fmt"

type T struct{ X int }

func main() {
	defer func() {
		r := recover()
		fmt.Println("recovered:", r)
		if e, ok := r.(error); ok {
			fmt.Println("error:", e.Error())
		}
	}()
	var p *T
	fmt.Println("before")
	fmt.Println(p.X)
}
