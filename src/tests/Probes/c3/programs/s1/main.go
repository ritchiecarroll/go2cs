package main

import "fmt"

const (
	Low = iota
	High
)

func main() {
	limits := [][2]int{Low: {1, 2}, High: {3, 4}}
	fmt.Println(limits)
}
