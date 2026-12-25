package main

import "fmt"

func main() {
	a := [2]int{1, 2}
	defer func() { fmt.Println(recover(), a) }()
	defer func() { a[0] = 9 }()
	panic(a)
}
