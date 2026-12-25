package main

import "fmt"

func a() { defer fmt.Println("a"); b() }
func b() { defer fmt.Println("b"); c() }
func c() { defer again(); panic("one") }
func again() {
	fmt.Println("again")
	panic("two")
}

func main() { defer fmt.Println("m"); a() }
