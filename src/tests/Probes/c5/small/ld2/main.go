package main

import "fmt"

func two() (int, int) { return 1, 2 }

func main() {
	for _, i := two(); i < 4; i++ {
		fmt.Println(i)
	}
}
