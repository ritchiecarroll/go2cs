package main

import "fmt"

func main() {
	done := make(chan bool)
	go func() {
		fmt.Println("worker")
		done <- true
	}()
	<-done
	fmt.Println("blocking")
	select {}
}
