package main

import "fmt"

func main() {
	done := make(chan bool)
	name := "ann"
	go func(x any) {
		fmt.Println("hello", x)
		done <- true
	}(name)
	<-done
	go func(x any) {
		fmt.Println("lit", x)
		done <- true
	}("lit")
	<-done
	go func(x any) {
		fmt.Println("int", x)
		done <- true
	}(5)
	<-done
	go func(x any, n int) {
		fmt.Println("two", x, n)
		done <- true
	}(name, 1)
	<-done
}
