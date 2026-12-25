package main

import "fmt"

func main() {
	for i := range 2 {
		for i = range 3 {
		}
		fmt.Println(i)
	}
	for _, v := range []int{7, 8} {
		for _, v = range []int{1, 2} {
		}
		fmt.Println(v)
	}
}
