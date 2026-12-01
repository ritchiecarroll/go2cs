package main

import "fmt"

type H struct{ f func(...int) }

func getz() func()           { fmt.Println("getz"); return func() { fmt.Println("z") } }
func getv() func(...int)     { fmt.Println("getv"); return func(xs ...int) { fmt.Println("v", xs) } }
func geth() *H               { fmt.Println("geth"); return &H{f: func(xs ...int) { fmt.Println("hf", xs) }} }
func mkxs() []int            { fmt.Println("mkxs"); return []int{7} }

func main() {
	xs := []int{1}
	defer getz()()
	defer getv()()
	defer getv()(xs...)
	defer geth().f(xs...)
	defer geth().f(mkxs()...)
	defer geth().f(1, 2)
	go getv()()
	done := make(chan bool)
	go func(xs ...int) { fmt.Println("lit", xs); done <- true }(xs...)
	<-done
	defer func(xs ...int) { fmt.Println("dlit", xs) }(xs...)
	xs[0] = 5
	fmt.Println("body done")
}
